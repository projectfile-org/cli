// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"kiota.ch/projectfile/core/v2/pkg/genlog"
)

// runValidateCmd drives validate against a directory, capturing both streams
// so the flat violation list and the returned error can be asserted together.
func runValidateCmd(t *testing.T, dir string) (string, error) {
	t.Helper()
	genlog.SetOutput(&bytes.Buffer{})
	t.Cleanup(func() { genlog.SetOutput(os.Stderr) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{cmdValidate, dir})
	err := rootCmd.Execute()
	return buf.String(), err
}

func TestValidateRejectsTOMLWithoutSpecVersion(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.toml", "[identity]\nnamespace = \"org.example\"\nname = \"demo\"\n")
	out, err := runValidateCmd(t, dir)
	if err == nil {
		t.Fatalf("a TOML document without spec_version validated clean: %s", out)
	}
	if !strings.Contains(out, "spec_version") {
		t.Fatalf("got %q, want the discriminator key named", out)
	}
}

func TestValidateAcceptsTOMLWithSpecVersion(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.toml", "spec_version = \"1\"\n\n[identity]\nnamespace = \"org.example\"\nname = \"demo\"\n")
	out, err := runValidateCmd(t, dir)
	if err != nil {
		t.Fatalf("document with spec_version = \"1\" failed: %s (%v)", out, err)
	}
}

func TestValidateRejectsUndeclaredArtifactExclude(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.yaml", "$schema: https://projectfile.org/schema/v1.json\nidentity:\n  namespace: org.example\n  name: demo\n"+
		"org:\n  projectfile:\n    architecture: [amd64]\n    artifacts:\n      cli:\n        kind: binary\n        path: dist/demo\n        exclude: [{arch: riscv64}]\n")
	out, err := runValidateCmd(t, dir)
	if err == nil {
		t.Fatalf("an exclude cell outside the declared architectures validated clean: %s", out)
	}
	if !strings.Contains(out, `arch "riscv64" is not in org.projectfile.architecture`) {
		t.Fatalf("got %q, want the undeclared cell named", out)
	}
}

// deployDocument is a valid document whose one unit runs the artifact named by runs, in the given shape.
func deployDocument(runs, shape string) string {
	return deployOverlayDocument(runs, shape, "")
}

// deployOverlayDocument is deployDocument with overlay appended as further deploy configurations.
func deployOverlayDocument(runs, shape, overlay string) string {
	return "$schema: https://projectfile.org/schema/v1.json\nidentity:\n  namespace: org.example\n  name: demo\n" +
		"org:\n  projectfile:\n    artifacts:\n      app:\n        kind: service\n        ports: [{port: 8080, name: http, speaks: http}]\n" +
		"    deploy:\n      default:\n        web:\n          runs: " + runs + "\n          shape: " + shape + "\n          offers:\n            site: {port: http, to: everyone, at: example.org}\n" + overlay
}

func TestValidateAcceptsResolvedDeploy(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.yaml", deployDocument("app", "scalable"))
	out, err := runValidateCmd(t, dir)
	if err != nil {
		t.Fatalf("a deploy unit running a declared service failed: %s (%v)", out, err)
	}
}

func TestValidateRejectsUnresolvedDeployReference(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.yaml", deployDocument("api", "scalable"))
	out, err := runValidateCmd(t, dir)
	if err == nil || !strings.Contains(err.Error(), "deploy or health reference") {
		t.Fatalf("got %v, want the reference failure", err)
	}
	if !strings.Contains(out, `org.projectfile.deploy.default.web.runs: artifact "api" is not declared`) {
		t.Fatalf("got %q, want the unit, field and missing name", out)
	}
}

func TestValidateRejectsDeploySchemaViolation(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.yaml", deployDocument("app", "deployment"))
	out, err := runValidateCmd(t, dir)
	if err == nil || !strings.Contains(err.Error(), "extension schema") {
		t.Fatalf("got %v, want the extension schema failure", err)
	}
	if !strings.Contains(out, "/org/projectfile/deploy/default/web/shape") {
		t.Fatalf("got %q, want the violating field located", out)
	}
}

func TestValidateRejectsAnOverlayOnlyAfterItsMerge(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.yaml", deployOverlayDocument("app", "scalable", "      dev:\n        web: {shape: deployment}\n"))
	out, err := runValidateCmd(t, dir)
	if err == nil || !strings.Contains(err.Error(), "extension schema") {
		t.Fatalf("got %v, want the extension schema failure", err)
	}
	if !strings.Contains(out, "/org/projectfile/deploy/dev/web/shape") {
		t.Fatalf("got %q, want the overlay field located", out)
	}
}

func TestValidateReportsAnInheritedViolationOnce(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "projectfile.yaml", deployOverlayDocument("app", "deployment", "      dev: {}\n"))
	out, _ := runValidateCmd(t, dir)
	if !strings.Contains(out, "(1 violation)") || strings.Contains(out, "/deploy/dev/") {
		t.Fatalf("got %q, want the default violation alone", out)
	}
}

func TestValidateNamesRepositoriesOriginRule(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{
			name: "none origin",
			body: "repositories:\n  - url: https://example.org/a\n    role: mirror\n  - url: https://example.org/b\n    role: archive\n",
			want: "2 entries, 0 marked role: origin, exactly one required",
		},
		{
			name: "two origin",
			body: "repositories:\n  - url: https://example.org/a\n    role: origin\n  - url: https://example.org/b\n    role: origin\n",
			want: "2 entries, 2 marked role: origin, exactly one required",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "projectfile.yaml", "schema: https://projectfile.org/schema/v1.json\n\nidentity:\n  namespace: org.example\n  name: demo\n\n"+tc.body)
			out, err := runValidateCmd(t, dir)
			if err == nil {
				t.Fatalf("broken origin cardinality validated clean: %s", out)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("got %q, want the count message %q", out, tc.want)
			}
			if !strings.Contains(out, "https://example.org/a") {
				t.Fatalf("got %q, want the entry URLs listed", out)
			}
			for _, raw := range []string{"maxItems", "max 1 items required"} {
				if strings.Contains(out, raw) {
					t.Fatalf("got %q, want the opaque schema wording replaced", out)
				}
			}
		})
	}
}

func TestValidateKeepsNonCardinalityRepositoriesFailures(t *testing.T) {
	dir := t.TempDir()
	// Two entries, exactly one origin — the cardinality rule holds, so a
	// malformed second entry must keep its own schema line.
	writeFile(t, dir, "projectfile.yaml", "$schema: https://projectfile.org/schema/v1.json\nidentity:\n  namespace: org.example\n  name: demo\n\nrepositories:\n  - url: https://example.org/a\n    role: origin\n  - not-a-map\n")
	out, err := runValidateCmd(t, dir)
	if err == nil {
		t.Fatalf("malformed entry validated clean: %s", out)
	}
	if strings.Contains(out, "exactly one required") {
		t.Fatalf("got %q, want the cardinality message absent", out)
	}
	if !strings.Contains(out, "/repositories/1") {
		t.Fatalf("got %q, want the per-entry failure kept", out)
	}
}
