// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT

package validate_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"projectfile.org/projectfile/cli/v3/internal/validate"
)

const (
	cachePath = "/app/cache"
	cacheData = "cache.data"
	keepCache = "cache"
)

// deployDoc loads the merged specification fixture, a document whose every deploy reference resolves.
func deployDoc(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile("testdata/deploy.yaml")
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(data, &doc))
	return doc
}

// at walks a dotted path below org.projectfile and returns the mapping there.
func at(doc map[string]any, dotted string) map[string]any {
	node := doc["org"].(map[string]any)["projectfile"].(map[string]any)
	for _, key := range strings.Split(dotted, ".") {
		node = node[key].(map[string]any)
	}
	return node
}

// sharedCache is a keeps map holding one keep shared from another unit's keep.
func sharedCache(from string) map[string]any {
	return map[string]any{keepCache: map[string]any{"at": cachePath, "from": from}}
}

func TestDeployReferencesPassTheSpecificationFixture(t *testing.T) {
	doc := deployDoc(t)
	assert.Empty(t, validate.DeployReferences(doc))
	require.NoError(t, validate.Namespaces(doc))
}

func TestDeployReferencesRefuseEachBrokenName(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(doc map[string]any)
		want   string
	}{
		{
			name:   "runs names no artifact",
			mutate: func(doc map[string]any) { at(doc, "deploy.default.cache")["runs"] = "redis" },
			want:   `org.projectfile.deploy.default.cache.runs: artifact "redis" is not declared in org.projectfile.artifacts`,
		},
		{
			name: "runs names an artifact with no ports that is not a service",
			mutate: func(doc map[string]any) {
				at(doc, "artifacts.forgejo-prune")["kind"] = "image"
			},
			want: `org.projectfile.deploy.default.prune.runs: artifact "forgejo-prune" has no ports and is not kind: service`,
		},
		{
			name:   "offer names no port",
			mutate: func(doc map[string]any) { at(doc, "deploy.default.cache.offers.resp")["port"] = "redis" },
			want:   `org.projectfile.deploy.default.cache.offers.resp.port: artifact "valkey" has no port named "redis"`,
		},
		{
			name:   "public name on a port that speaks no http",
			mutate: func(doc map[string]any) { at(doc, "deploy.default.forge.offers.git")["at"] = "ssh.example.org" },
			want:   `org.projectfile.deploy.default.forge.offers.git.at: port "ssh" of artifact "forgejo" speaks "ssh", a public name needs speaks: http`,
		},
		{
			name: "public name on a port that says nothing about what it speaks",
			mutate: func(doc map[string]any) {
				ports := at(doc, "artifacts.website")["ports"].([]any)
				delete(ports[0].(map[string]any), "speaks")
			},
			want: `org.projectfile.deploy.default.site.offers.web.at: port "http" of artifact "website" speaks "", a public name needs speaks: http`,
		},
		{
			name:   "need names no unit",
			mutate: func(doc map[string]any) { at(doc, "deploy.default.forge.needs")["speed"] = "unit:memcached" },
			want:   `org.projectfile.deploy.default.forge.needs.speed: unit "memcached" is not declared in org.projectfile.deploy`,
		},
		{
			name:   "object need names no unit",
			mutate: func(doc map[string]any) { at(doc, "deploy.default.forge.needs.records")["is"] = "unit:mysql" },
			want:   `org.projectfile.deploy.default.forge.needs.records: unit "mysql" is not declared in org.projectfile.deploy`,
		},
		{
			name:   "fill names no setting",
			mutate: func(doc map[string]any) { at(doc, "deploy.default.forge.needs.records.fills")["host"] = "db-hostname" },
			want:   `org.projectfile.deploy.default.forge.needs.records.fills.host: artifact "forgejo" has no setting "db-hostname"`,
		},
		{
			name: "protocol fill names no setting",
			mutate: func(doc map[string]any) {
				at(doc, "deploy.default.forge.needs.records.fills")["protocol"] = map[string]any{"setting": "db-flavour", "as": map[string]any{"postgresql": "postgres"}}
			},
			want: `org.projectfile.deploy.default.forge.needs.records.fills.protocol: artifact "forgejo" has no setting "db-flavour"`,
		},
		{
			name: "shared keep names no keep",
			mutate: func(doc map[string]any) {
				at(doc, "deploy.default.site")["keeps"] = sharedCache("cache.nothing")
			},
			want: `org.projectfile.deploy.default.site.keeps.cache.from: unit "cache" keeps no "nothing" in this configuration`,
		},
		{
			name: "shared keep names the unit's own keep",
			mutate: func(doc map[string]any) {
				at(doc, "deploy.default.cache.keeps")["mirror"] = sharedCache(cacheData)[keepCache]
			},
			want: `org.projectfile.deploy.default.cache.keeps.mirror.from: "cache.data" is this unit’s own keep`,
		},
		{
			name: "shared keep names another shared keep",
			mutate: func(doc map[string]any) {
				at(doc, "deploy.default.site")["keeps"] = sharedCache(cacheData)
				at(doc, "deploy.default.database")["keeps"] = sharedCache("site.cache")
			},
			want: `org.projectfile.deploy.default.database.keeps.cache.from: "site.cache" is itself shared, name its owner`,
		},
		{
			name: "health override names no artifact",
			mutate: func(doc map[string]any) {
				at(doc, "health.artifacts")["wireguard"] = map[string]any{"liveness": map[string]any{keyCommand: []any{"true"}}}
			},
			want: `org.projectfile.health.artifacts.wireguard: artifact "wireguard" is not declared in org.projectfile.artifacts`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := deployDoc(t)
			tc.mutate(doc)
			assert.Equal(t, []string{tc.want}, validate.DeployReferences(doc))
		})
	}
}

func TestDeployReferencesAcceptAKeepSharedFromItsOwner(t *testing.T) {
	doc := deployDoc(t)
	keeps := sharedCache(cacheData)
	keeps[keepCache].(map[string]any)["read-only"] = true
	at(doc, "deploy.default.site")["keeps"] = keeps
	assert.Empty(t, validate.DeployReferences(doc))
	require.NoError(t, validate.Namespaces(doc))
}

func TestDeployReferencesAcceptAPortedArtifactOfAnyKind(t *testing.T) {
	doc := deployDoc(t)
	delete(at(doc, "artifacts.valkey"), "kind")
	assert.Empty(t, validate.DeployReferences(doc))
}

func TestDeployReferencesIgnoreADocumentWithoutDeploy(t *testing.T) {
	assert.Empty(t, validate.DeployReferences(minimalValidDoc()))
}

func TestNamespacesRefuseABrokenSubtreeAtItsDocumentPath(t *testing.T) {
	doc := deployDoc(t)
	at(doc, "deploy.default.prune")["shape"] = "cron"
	err := validate.Namespaces(doc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "/org/projectfile/deploy/default/prune/shape")
}

func TestNamespacesRefuseAShellStringHealthCheck(t *testing.T) {
	doc := deployDoc(t)
	at(doc, "health")["liveness"] = map[string]any{keyCommand: "livecheck.d || exit 1"}
	err := validate.Namespaces(doc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "/org/projectfile/health/liveness/command")
}

func TestNamespacesAcceptAnAnswersCheck(t *testing.T) {
	doc := deployDoc(t)
	at(doc, "health")["answers"] = map[string]any{keyCommand: []any{"answercheck.d"}}
	require.NoError(t, validate.Namespaces(doc))
}

func TestNamespacesRefuseAShellStringAnswersCheck(t *testing.T) {
	doc := deployDoc(t)
	at(doc, "health")["answers"] = map[string]any{keyCommand: "nc -z $PF_TEST_HOST $PF_TEST_PORT"}
	err := validate.Namespaces(doc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "/org/projectfile/health/answers/command")
}

func TestNamespacesStopTimeoutIsATimeDuration(t *testing.T) {
	for _, ok := range []string{"PT0S", "PT2M", "PT1H2M3S"} {
		doc := deployDoc(t)
		at(doc, "health")[keyStopTimeout] = ok
		require.NoError(t, validate.Namespaces(doc), ok)
	}
	for _, bad := range []string{"P1D", "PT", "20s"} {
		doc := deployDoc(t)
		at(doc, "health")[keyStopTimeout] = bad
		err := validate.Namespaces(doc)
		require.Error(t, err, bad)
		assert.Contains(t, err.Error(), "/org/projectfile/health/stop-timeout")
	}
}

func TestNamespacesNeedAtIsAnAbsolutePath(t *testing.T) {
	for _, ok := range []string{"/", "/app/.i2p/netDb"} {
		doc := deployDoc(t)
		at(doc, "deploy.default.prune")["needs"] = map[string]any{"netdb": map[string]any{"is": "i2p-netdb", "at": ok}}
		require.NoError(t, validate.Namespaces(doc), ok)
	}
	for _, bad := range []string{"", "netDb", "./netDb"} {
		doc := deployDoc(t)
		at(doc, "deploy.default.prune")["needs"] = map[string]any{"netdb": map[string]any{"is": "i2p-netdb", "at": bad}}
		err := validate.Namespaces(doc)
		require.Error(t, err, bad)
		assert.Contains(t, err.Error(), "/org/projectfile/deploy/default/prune/needs/netdb", bad)
	}
}

const keyStopTimeout = "stop-timeout"

// keyCommand is the field every health check carries.
const keyCommand = "command"

func TestConfigurationsMergeEachOverlayOverDefault(t *testing.T) {
	configurations := validate.Configurations(at(deployDoc(t), "deploy"))
	require.Len(t, configurations, 2)
	assert.Len(t, configurations["default"], 7)
	dev := configurations["dev"]
	assert.Equal(t, "medium", dev["forge"].(map[string]any)["size"])
	assert.Equal(t, "forgejo", dev["forge"].(map[string]any)["runs"])
	assert.NotContains(t, dev, "prune")
	assert.NotContains(t, dev, "tunnel")
	assert.Equal(t, "large", configurations["default"]["forge"].(map[string]any)["size"])
}

func TestConfigurationsRenderAnEmptyOverlayAsDefault(t *testing.T) {
	deploy := at(deployDoc(t), "deploy")
	deploy["ci"] = nil
	assert.Equal(t, validate.Configurations(deploy)["default"], validate.Configurations(deploy)["ci"])
}

func TestDeployReferencesNameTheOverlayThatBreaksOne(t *testing.T) {
	doc := deployDoc(t)
	at(doc, "deploy.dev")["cache"] = nil
	assert.Equal(t, []string{
		`org.projectfile.deploy.dev.forge.needs.speed: unit "cache" is not declared in org.projectfile.deploy`,
	}, validate.DeployReferences(doc))
}

func TestDeployReferencesReportAnInheritedBreakOnce(t *testing.T) {
	doc := deployDoc(t)
	at(doc, "deploy.default.site")["runs"] = "nginx"
	assert.Equal(t, []string{
		`org.projectfile.deploy.default.site.runs: artifact "nginx" is not declared in org.projectfile.artifacts`,
	}, validate.DeployReferences(doc))
}

func TestDeployOverlaysPassTheSpecificationFixture(t *testing.T) {
	require.NoError(t, validate.DeployOverlays(deployDoc(t)))
}

func TestDeployOverlaysRefuseAMergedResultAtItsOverlayPath(t *testing.T) {
	for _, tc := range []struct {
		name    string
		overlay map[string]any
		want    string
	}{
		{"bad value", map[string]any{"forge": map[string]any{"shape": "cron"}}, "/org/projectfile/deploy/dev/forge/shape"},
		{"new unit missing runs", map[string]any{"extra": map[string]any{"shape": "once"}}, "/org/projectfile/deploy/dev/extra"},
		{"schedule without cadence", map[string]any{"prune": map[string]any{"every": nil}}, "/org/projectfile/deploy/dev/prune"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := deployDoc(t)
			at(doc, "deploy")["dev"] = tc.overlay
			err := validate.DeployOverlays(doc)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestDeployOverlaysSkipADocumentWithoutDefault(t *testing.T) {
	doc := deployDoc(t)
	delete(at(doc, "deploy"), "default")
	require.NoError(t, validate.DeployOverlays(doc))
}
