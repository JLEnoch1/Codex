package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUT004ImmutableProfileIdentitySet(t *testing.T) {
	t.Run("complete pinned local set", func(t *testing.T) {
		root, paths := materializeProfileFixture(t)
		profile, err := LoadPinnedProfile(root, paths)
		if err != nil || profile.ProfileID != "profile:test-fixed" {
			expectedUT004Failure(t, "complete pinned local profile was rejected")
		}
	})

	negative := []struct {
		name   string
		mutate func(*testing.T, string, *ProfilePaths)
	}{
		{
			name: "missing identity",
			mutate: func(t *testing.T, root string, paths *ProfilePaths) {
				if err := os.Remove(filepath.Join(root, paths.Rule)); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "digest mismatch",
			mutate: func(t *testing.T, root string, paths *ProfilePaths) {
				if err := os.WriteFile(
					filepath.Join(root, paths.Template),
					[]byte("changed-template"),
					0o600,
				); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "capability producer mismatch",
			mutate: func(t *testing.T, root string, paths *ProfilePaths) {
				capabilityPath := filepath.Join(root, paths.Capability)
				var capability map[string]any
				readJSON(t, capabilityPath, &capability)
				capability["producer"].(map[string]any)["sha256"] = digestOf([]byte("wrong-engine"))
				writeJSON(t, capabilityPath, capability)
			},
		},
		{
			name: "mutable image tag",
			mutate: func(t *testing.T, root string, paths *ProfilePaths) {
				imagePath := filepath.Join(root, paths.Image)
				content := []byte("eclipse-temurin:17")
				if err := os.WriteFile(imagePath, content, 0o600); err != nil {
					t.Fatal(err)
				}
				rewriteProfileDigest(t, filepath.Join(root, paths.Profile), "image_sha256", digestOf(content))
			},
		},
		{
			name: "implicit host tool",
			mutate: func(_ *testing.T, _ string, paths *ProfilePaths) {
				paths.Engine = ""
			},
		},
		{
			name: "outside-root identity",
			mutate: func(t *testing.T, root string, paths *ProfilePaths) {
				outside := filepath.Join(filepath.Dir(root), "outside-rule.json")
				if err := os.WriteFile(outside, []byte("{}"), 0o600); err != nil {
					t.Fatal(err)
				}
				paths.Rule = "../outside-rule.json"
			},
		},
	}

	for _, item := range negative {
		t.Run(item.name, func(t *testing.T) {
			caseRoot, casePaths := materializeProfileFixture(t)
			item.mutate(t, caseRoot, &casePaths)
			if _, err := LoadPinnedProfile(caseRoot, casePaths); err == nil {
				expectedUT004Failure(t, item.name+" satisfied the immutable profile")
			}
		})
	}
}

func materializeProfileFixture(t *testing.T) (string, ProfilePaths) {
	t.Helper()
	fixtureRoot := filepath.Join("..", "..", "testdata", "contracts", "profile-identities")
	root := t.TempDir()
	paths := ProfilePaths{
		Profile:    "scan-profile.json",
		Capability: "engine-capability.json",
		Rule:       "rule.json",
		Policy:     "policy.json",
		Engine:     "engine.bin",
		Image:      "image.ref",
		Platform:   "platform.json",
		Summary:    "summary.xml",
		Template:   "report.tmpl",
		Isolation:  "isolation.json",
		Seccomp:    "seccomp.json",
	}

	digests := make(map[string]string)
	assets := map[string]string{
		"rule_sha256":      paths.Rule,
		"policy_sha256":    paths.Policy,
		"engine_sha256":    paths.Engine,
		"image_sha256":     paths.Image,
		"platform_sha256":  paths.Platform,
		"summary_sha256":   paths.Summary,
		"template_sha256":  paths.Template,
		"isolation_sha256": paths.Isolation,
		"seccomp_sha256":   paths.Seccomp,
	}
	for field, relative := range assets {
		content, err := os.ReadFile(filepath.Join(fixtureRoot, relative))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, relative), content, 0o600); err != nil {
			t.Fatal(err)
		}
		digests[field] = digestOf(content)
	}

	profile := map[string]any{
		"schema_version":   "scan-profile/v1",
		"profile_id":       "profile:test-fixed",
		"rule_sha256":      digests["rule_sha256"],
		"policy_sha256":    digests["policy_sha256"],
		"engine_sha256":    digests["engine_sha256"],
		"image_sha256":     digests["image_sha256"],
		"platform_sha256":  digests["platform_sha256"],
		"summary_sha256":   digests["summary_sha256"],
		"template_sha256":  digests["template_sha256"],
		"isolation_sha256": digests["isolation_sha256"],
		"seccomp_sha256":   digests["seccomp_sha256"],
		"limits": map[string]any{
			"wall_seconds":   300,
			"cpu_count":      2,
			"memory_bytes":   4294967296,
			"pids":           64,
			"output_bytes":   1073741824,
			"contract_bytes": 16777216,
		},
	}
	writeJSON(t, filepath.Join(root, paths.Profile), profile)

	var capability map[string]any
	readJSON(t, filepath.Join(fixtureRoot, "engine-capability.template.json"), &capability)
	capability["producer"].(map[string]any)["sha256"] = digests["engine_sha256"]
	writeJSON(t, filepath.Join(root, paths.Capability), capability)
	return root, paths
}

func rewriteProfileDigest(t *testing.T, path, field, digest string) {
	t.Helper()
	var profile map[string]any
	readJSON(t, path, &profile)
	profile[field] = digest
	writeJSON(t, path, profile)
}

func digestOf(content []byte) string {
	digest := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(digest[:])
}

func readJSON(t *testing.T, path string, destination any) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, destination); err != nil {
		t.Fatal(err)
	}
}

func writeJSON(t *testing.T, path string, value any) {
	t.Helper()
	content, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func expectedUT004Failure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "UT-004"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, strings.TrimSpace(message))
}
