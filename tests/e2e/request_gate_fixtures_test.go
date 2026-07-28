package e2e_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"apk-source-sink/internal/contracts"
)

type requestGateManifest struct {
	SchemaVersion    string    `json:"schema_version"`
	VerificationTime time.Time `json:"verification_time"`
	AcceptedSubject  string    `json:"accepted_subject"`
	Artifacts        []struct {
		APKRef            string   `json:"apk_ref"`
		APKSHA256         string   `json:"apk_sha256"`
		SizeBytes         int64    `json:"size_bytes"`
		AuthorizationRefs []string `json:"authorization_refs"`
	} `json:"artifacts"`
	Shared struct {
		ProfileRef                string `json:"profile_ref"`
		AllowlistRef              string `json:"allowlist_ref"`
		ExplicitEmptyAllowlistRef string `json:"explicit_empty_allowlist_ref"`
	} `json:"shared"`
	OutputOracles map[string]struct {
		Path           string `json:"path"`
		Setup          string `json:"setup"`
		SeedRef        string `json:"seed_ref"`
		SentinelRef    string `json:"sentinel_ref"`
		SentinelSHA256 string `json:"sentinel_sha256"`
		Eligible       bool   `json:"eligible"`
	} `json:"output_oracles"`
	Scenarios []struct {
		Name             string  `json:"name"`
		APKRef           string  `json:"apk_ref"`
		AuthorizationRef *string `json:"authorization_ref"`
		AllowlistRef     *string `json:"allowlist_ref"`
		OutputOracle     string  `json:"output_oracle"`
		ExpectedDecision string  `json:"expected_decision"`
		ExpectedReason   string  `json:"expected_reason"`
	} `json:"scenarios"`
}

type authorizationFixture struct {
	Subject    string    `json:"subject"`
	APKSHA256  string    `json:"apk_sha256"`
	ValidFrom  time.Time `json:"valid_from"`
	ValidUntil time.Time `json:"valid_until"`
}

func TestRequestGateFixtures(t *testing.T) {
	root := requestGateRepositoryRoot(t)
	fixtureRoot := filepath.Join(root, "testdata", "fixtures", "request-gate")
	var manifest requestGateManifest
	readRequestGateJSON(t, filepath.Join(fixtureRoot, "manifest.json"), &manifest)

	if manifest.SchemaVersion != "request-gate-fixtures/v1" ||
		manifest.AcceptedSubject == "" || len(manifest.Artifacts) == 0 {
		t.Fatal("fixture manifest lacks a frozen version, scope, or artifact")
	}

	artifactDigests := make(map[string]string)
	authorizedRefs := make(map[string]bool)
	for _, artifact := range manifest.Artifacts {
		raw := readRequestGateFile(t, fixtureRoot, artifact.APKRef)
		if int64(len(raw)) != artifact.SizeBytes || requestGateDigest(raw) != artifact.APKSHA256 {
			t.Fatalf("artifact %q does not match its frozen identity", artifact.APKRef)
		}
		if len(artifact.AuthorizationRefs) == 0 {
			t.Fatalf("artifact %q has no explicit authorization fixtures", artifact.APKRef)
		}
		artifactDigests[artifact.APKRef] = artifact.APKSHA256
		for _, reference := range artifact.AuthorizationRefs {
			authorizedRefs[reference] = true
		}
	}

	profileRaw := readRequestGateFile(t, fixtureRoot, manifest.Shared.ProfileRef)
	if err := contracts.ValidateContract("DC-006", profileRaw); err != nil {
		t.Fatalf("profile fixture is invalid: %v", err)
	}
	for _, reference := range []string{
		manifest.Shared.AllowlistRef,
		manifest.Shared.ExplicitEmptyAllowlistRef,
	} {
		if err := contracts.ValidateContract("DC-003", readRequestGateFile(t, fixtureRoot, reference)); err != nil {
			t.Fatalf("allowlist fixture %q is invalid: %v", reference, err)
		}
	}

	requiredScenarios := map[string]bool{
		"authorized":               false,
		"missing-authorization":    false,
		"expired-authorization":    false,
		"valid-but-out-of-scope":   false,
		"artifact-mismatched":      false,
		"missing-allowlist":        false,
		"explicit-empty-allowlist": false,
		"absent-output":            false,
		"existing-empty-output":    false,
		"non-empty-output":         false,
	}
	for _, scenario := range manifest.Scenarios {
		if _, required := requiredScenarios[scenario.Name]; !required {
			t.Fatalf("unexpected request-gate scenario %q", scenario.Name)
		}
		requiredScenarios[scenario.Name] = true
		artifactDigest, exists := artifactDigests[scenario.APKRef]
		if !exists {
			t.Fatalf("scenario %q references an unfrozen APK", scenario.Name)
		}
		if _, exists := manifest.OutputOracles[scenario.OutputOracle]; !exists {
			t.Fatalf("scenario %q lacks an output oracle", scenario.Name)
		}
		if scenario.ExpectedDecision == "REJECT" && scenario.ExpectedReason == "" {
			t.Fatalf("scenario %q lacks a stable rejection reason", scenario.Name)
		}
		if scenario.AuthorizationRef != nil {
			verifyAuthorizationFixture(
				t,
				fixtureRoot,
				*scenario.AuthorizationRef,
				scenario.Name,
				manifest,
				artifactDigest,
				authorizedRefs,
			)
		}
		if scenario.AllowlistRef != nil {
			if err := contracts.ValidateContract(
				"DC-003",
				readRequestGateFile(t, fixtureRoot, *scenario.AllowlistRef),
			); err != nil {
				t.Fatalf("scenario %q has an invalid allowlist: %v", scenario.Name, err)
			}
		}
	}
	for name, present := range requiredScenarios {
		if !present {
			t.Fatalf("required request-gate scenario %q is missing", name)
		}
	}

	absent := manifest.OutputOracles["absent"]
	empty := manifest.OutputOracles["existing_empty"]
	nonEmpty := manifest.OutputOracles["non_empty"]
	if !absent.Eligible || absent.Setup != "leave_absent" ||
		!empty.Eligible || empty.Setup != "create_empty_directory" ||
		nonEmpty.Eligible || nonEmpty.Setup != "copy_seed_directory" {
		t.Fatal("absent, existing-empty, and non-empty output oracles are not distinct")
	}
	sentinel := readRequestGateFile(t, fixtureRoot, nonEmpty.SentinelRef)
	if requestGateDigest(sentinel) != nonEmpty.SentinelSHA256 {
		t.Fatal("non-empty output sentinel does not match its frozen identity")
	}
}

func verifyAuthorizationFixture(
	t *testing.T,
	root, reference, scenarioName string,
	manifest requestGateManifest,
	artifactDigest string,
	authorizedRefs map[string]bool,
) {
	t.Helper()
	if !authorizedRefs[reference] {
		t.Fatalf("scenario %q uses authorization not bound in artifact manifest", scenarioName)
	}
	raw := readRequestGateFile(t, root, reference)
	if err := contracts.ValidateContract("DC-002", raw); err != nil {
		t.Fatalf("authorization %q is structurally invalid: %v", reference, err)
	}
	var authorization authorizationFixture
	if err := json.Unmarshal(raw, &authorization); err != nil {
		t.Fatal(err)
	}
	current := !manifest.VerificationTime.Before(authorization.ValidFrom) &&
		manifest.VerificationTime.Before(authorization.ValidUntil)
	switch scenarioName {
	case "expired-authorization":
		if current || authorization.Subject != manifest.AcceptedSubject ||
			authorization.APKSHA256 != artifactDigest {
			t.Fatal("expired authorization has a second invalidating difference")
		}
	case "valid-but-out-of-scope":
		if !current || authorization.Subject == manifest.AcceptedSubject ||
			authorization.APKSHA256 != artifactDigest {
			t.Fatal("out-of-scope authorization is invalid for a reason other than scope")
		}
	case "artifact-mismatched":
		if !current || authorization.Subject != manifest.AcceptedSubject ||
			authorization.APKSHA256 == artifactDigest {
			t.Fatal("artifact-mismatch authorization has a second invalidating difference")
		}
	default:
		if !current || authorization.Subject != manifest.AcceptedSubject ||
			authorization.APKSHA256 != artifactDigest {
			t.Fatalf("scenario %q lacks current in-scope artifact authorization", scenarioName)
		}
	}
}

func readRequestGateJSON(t *testing.T, path string, target any) {
	t.Helper()
	if err := json.Unmarshal(readRequestGateFile(t, filepath.Dir(path), filepath.Base(path)), target); err != nil {
		t.Fatal(err)
	}
}

func readRequestGateFile(t *testing.T, root, reference string) []byte {
	t.Helper()
	path, err := contracts.ResolveRegularFile(root, reference)
	if err != nil {
		t.Fatalf("unsafe fixture reference %q: %v", reference, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func requestGateDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func requestGateRepositoryRoot(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			t.Fatal("repository root not found")
		}
		directory = parent
	}
}
