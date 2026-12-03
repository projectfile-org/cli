// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT

package validate

import (
	"fmt"
	"sort"
	"strings"

	"kiota.ch/projectfile/core/v2/pkg/genlog"
	"kiota.ch/projectfile/core/v2/pkg/mergepatch"
)

// unitPrefix marks a need that names another unit of the same deployment.
const unitPrefix = "unit:"

// defaultConfiguration names the base configuration every other one overlays.
const defaultConfiguration = "default"

// DeployReferences reports every org.projectfile.deploy and org.projectfile.health name that resolves to nothing.
func DeployReferences(doc map[string]any) []string {
	projectfile, _ := child(child(doc, "org"), "projectfile").(map[string]any)
	artifacts, _ := projectfile["artifacts"].(map[string]any)
	deploy, _ := projectfile["deploy"].(map[string]any)
	configurations := Configurations(deploy)
	inherited := map[string]bool{}
	for _, line := range unitReferences(artifacts, configurations[defaultConfiguration]) {
		inherited[line] = true
	}
	var out []string
	for _, name := range sortedKeys(configurations) {
		for _, line := range unitReferences(artifacts, configurations[name]) {
			skip := name != defaultConfiguration && inherited[line]
			genlog.Debug("deploy reference finding", "configuration", name, "finding", line, "inherited", skip)
			if !skip {
				out = append(out, "org.projectfile.deploy."+name+"."+line)
			}
		}
	}
	health, _ := projectfile["health"].(map[string]any)
	overrides, _ := health["artifacts"].(map[string]any)
	for _, name := range sortedKeys(overrides) {
		if _, ok := artifacts[name]; !ok {
			out = append(out, fmt.Sprintf("org.projectfile.health.artifacts.%s: artifact %q is not declared in org.projectfile.artifacts", name, name))
		}
	}
	return out
}

// Configurations returns each configuration of deploy by name, every overlay merged over default per RFC 7386.
func Configurations(deploy map[string]any) map[string]map[string]any {
	base, _ := deploy[defaultConfiguration].(map[string]any)
	out := map[string]map[string]any{}
	for name, overlay := range deploy {
		merged := base
		if name != defaultConfiguration && overlay != nil {
			merged, _ = mergepatch.Apply(base, overlay).(map[string]any)
		}
		genlog.Debug("deploy configuration expanded", "configuration", name, "units", len(merged))
		out[name] = merged
	}
	return out
}

// DeployOverlays checks every configuration but default after its merge over default, at its own document path.
func DeployOverlays(doc map[string]any) error {
	projectfile, _ := child(child(doc, "org"), "projectfile").(map[string]any)
	deploy, _ := projectfile["deploy"].(map[string]any)
	if _, ok := deploy[defaultConfiguration].(map[string]any); !ok {
		genlog.Debug("deploy overlays skipped", "reason", "no default configuration", "configurations", len(deploy))
		return nil
	}
	overlays := map[string]any{}
	for name, units := range Configurations(deploy) {
		if name != defaultConfiguration {
			overlays[name] = units
		}
	}
	genlog.Debug("deploy overlays checked", "overlays", len(overlays))
	wrapped := map[string]any{"org": map[string]any{"projectfile": map[string]any{"deploy": overlays}}}
	return validateAgainst(ConfigurationsURL, wrapped)
}

// unitReferences reports each unresolved name of one configuration, located from its unit.
func unitReferences(artifacts, units map[string]any) []string {
	var out []string
	for _, unit := range sortedKeys(units) {
		body, _ := units[unit].(map[string]any)
		runs, _ := body["runs"].(string)
		artifact, declared := artifacts[runs].(map[string]any)
		genlog.Debug("deploy reference check", "unit", unit, "runs", runs, "declared", declared)
		out = append(out, keepReferences(unit, units, body)...)
		switch {
		case runs == "":
			continue
		case !declared:
			out = append(out, fmt.Sprintf("%s.runs: artifact %q is not declared in org.projectfile.artifacts", unit, runs))
			continue
		case !runnable(artifact):
			out = append(out, fmt.Sprintf("%s.runs: artifact %q has no ports and is not kind: service", unit, runs))
		}
		out = append(out, offerReferences(unit, runs, artifact, body)...)
		out = append(out, needReferences(unit, runs, artifact, units, body)...)
	}
	return out
}

// runnable reports whether an artifact is something a unit can run.
func runnable(artifact map[string]any) bool {
	_, ports := artifact["ports"]
	return ports || artifact["kind"] == "service"
}

// offerReferences checks each offer's port against the artifact's named ports and its public name against `speaks: http`.
func offerReferences(at, runs string, artifact, unit map[string]any) []string {
	offers, _ := unit["offers"].(map[string]any)
	ports := namedPorts(artifact)
	var out []string
	for _, offer := range sortedKeys(offers) {
		body, _ := offers[offer].(map[string]any)
		port, _ := body["port"].(string)
		speaks, named := ports[port]
		genlog.Debug("deploy offer check", "offer", offer, "port", port, "named", named, "speaks", speaks)
		if !named {
			out = append(out, fmt.Sprintf("%s.offers.%s.port: artifact %q has no port named %q", at, offer, runs, port))
			continue
		}
		if _, public := body["at"]; public && speaks != "http" {
			out = append(out, fmt.Sprintf("%s.offers.%s.at: port %q of artifact %q speaks %q, a public name needs speaks: http", at, offer, port, runs, speaks))
		}
	}
	return out
}

// keepReferences checks each shared keep names an owned keep of another unit in the same configuration.
func keepReferences(at string, units, unit map[string]any) []string {
	keeps, _ := unit["keeps"].(map[string]any)
	var out []string
	for _, keep := range sortedKeys(keeps) {
		body, _ := keeps[keep].(map[string]any)
		from, shared := body["from"].(string)
		if !shared {
			continue
		}
		owner, name, _ := strings.Cut(from, ".")
		target, _ := units[owner].(map[string]any)
		owned, _ := target["keeps"].(map[string]any)
		source, found := owned[name].(map[string]any)
		_, chained := source["from"]
		genlog.Debug("deploy shared keep check", "unit", at, "keep", keep, "from", from, "found", found, "chained", chained)
		switch {
		case owner == at:
			out = append(out, fmt.Sprintf("%s.keeps.%s.from: %q is this unit’s own keep", at, keep, from))
		case !found:
			out = append(out, fmt.Sprintf("%s.keeps.%s.from: unit %q keeps no %q in this configuration", at, keep, owner, name))
		case chained:
			out = append(out, fmt.Sprintf("%s.keeps.%s.from: %q is itself shared, name its owner", at, keep, from))
		}
	}
	return out
}

// namedPorts maps each named port of an artifact to what it speaks.
func namedPorts(artifact map[string]any) map[string]string {
	list, _ := artifact["ports"].([]any)
	out := map[string]string{}
	for _, item := range list {
		port, _ := item.(map[string]any)
		if name, ok := port["name"].(string); ok {
			out[name], _ = port["speaks"].(string)
		}
	}
	return out
}

// needReferences checks each need's unit name against the deployment and each filled setting against the artifact.
func needReferences(at, runs string, artifact, units, unit map[string]any) []string {
	needs, _ := unit["needs"].(map[string]any)
	settings, _ := artifact["settings"].(map[string]any)
	var out []string
	for _, need := range sortedKeys(needs) {
		capability, _ := needs[need].(string)
		body, _ := needs[need].(map[string]any)
		if is, ok := body["is"].(string); ok {
			capability = is
		}
		genlog.Debug("deploy need check", "need", need, "is", capability)
		if target, ok := strings.CutPrefix(capability, unitPrefix); ok {
			if _, found := units[target]; !found {
				out = append(out, fmt.Sprintf("%s.needs.%s: unit %q is not declared in org.projectfile.deploy", at, need, target))
			}
		}
		fills, _ := body["fills"].(map[string]any)
		for _, part := range sortedKeys(fills) {
			setting, _ := fills[part].(string)
			if object, ok := fills[part].(map[string]any); ok {
				setting, _ = object["setting"].(string)
			}
			if _, found := settings[setting]; !found {
				out = append(out, fmt.Sprintf("%s.needs.%s.fills.%s: artifact %q has no setting %q", at, need, part, runs, setting))
			}
		}
	}
	return out
}

// sortedKeys returns the keys of m in order.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
