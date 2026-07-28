package security_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

type lockedInput struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	SHA256     string `json:"sha256"`
	Source     string `json:"source"`
	VerifiedBy string `json:"verified_by"`
	Status     string `json:"status"`
}

type toolchainLock struct {
	SchemaVersion string `json:"schema_version"`
	RuntimePolicy struct {
		ScanTimeDownloads bool   `json:"scan_time_downloads"`
		ScanNetwork       string `json:"scan_network"`
	} `json:"runtime_policy"`
	Inputs []lockedInput `json:"inputs"`
}

type releaseBundle struct {
	SchemaVersion string `json:"schema_version"`
	Artifacts     []struct {
		Path    string `json:"path"`
		SHA256  string `json:"sha256"`
		License string `json:"license"`
	} `json:"artifacts"`
}

func TestSEC008ABuildInputsAreImmutableAndOffline(t *testing.T) {
	root := repositoryRoot(t)
	var lock toolchainLock
	readJSONOrExpectedFailure(t, filepath.Join(root, "build/lockfiles/toolchain.lock.json"), &lock)

	if lock.SchemaVersion != "toolchain-lock/v1" {
		expectedFailure(t, "toolchain lock schema is not toolchain-lock/v1")
	}
	if lock.RuntimePolicy.ScanTimeDownloads {
		expectedFailure(t, "scan-time downloads are enabled")
	}
	if lock.RuntimePolicy.ScanNetwork != "NONE" {
		expectedFailure(t, "scan network policy is not NONE")
	}

	required := map[string]bool{
		"go": false, "jdk": false, "flowdroid": false, "soot": false,
		"android-platform": false, "stubdroid": false, "fixed-rule": false,
		"jadx": false, "playwright": false, "syft": false,
	}
	for _, input := range lock.Inputs {
		if _, ok := required[input.Name]; !ok {
			expectedFailure(t, fmt.Sprintf("unexpected build input %q", input.Name))
		}
		if required[input.Name] {
			expectedFailure(t, fmt.Sprintf("duplicate build input %q", input.Name))
		}
		required[input.Name] = true
		if input.Version == "" || input.Source == "" || input.VerifiedBy == "" {
			expectedFailure(t, fmt.Sprintf("%s lacks version, source, or verification provenance", input.Name))
		}
		if !digestPattern.MatchString(input.SHA256) {
			expectedFailure(t, fmt.Sprintf("%s lacks an immutable sha256 identity", input.Name))
		}
		if input.Status != "VERIFIED" {
			expectedFailure(t, fmt.Sprintf("%s identity is not VERIFIED", input.Name))
		}
		lowerSource := strings.ToLower(input.Source)
		if strings.Contains(lowerSource, ":latest") || strings.Contains(lowerSource, "/latest") {
			expectedFailure(t, fmt.Sprintf("%s uses a mutable latest source", input.Name))
		}
	}
	for name, present := range required {
		if !present {
			expectedFailure(t, fmt.Sprintf("required build input %s is missing", name))
		}
	}
}

func TestSEC008BFinalReleasePackageIsComplete(t *testing.T) {
	root := repositoryRoot(t)
	var spdx map[string]any
	readJSONOrExpectedFailure(t, filepath.Join(root, "build/sbom/candidate.spdx.json"), &spdx)
	if spdx["spdxVersion"] != "SPDX-2.3" {
		expectedFailure(t, "candidate SBOM is absent or not SPDX-2.3")
	}

	notice, err := os.ReadFile(filepath.Join(root, "build/manifests/NOTICE"))
	if err != nil || len(strings.TrimSpace(string(notice))) == 0 {
		expectedFailure(t, "final NOTICE package is missing or empty")
	}

	var bundle releaseBundle
	readJSONOrExpectedFailure(t, filepath.Join(root, "build/manifests/release-bundle.json"), &bundle)
	if bundle.SchemaVersion != "release-bundle/v1" || len(bundle.Artifacts) == 0 {
		expectedFailure(t, "release bundle has no versioned artifact inventory")
	}
	for _, artifact := range bundle.Artifacts {
		if artifact.Path == "" || !digestPattern.MatchString(artifact.SHA256) || artifact.License == "" {
			expectedFailure(t, "a shipped artifact lacks path, digest, or license")
		}
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repository root not found")
		}
		dir = parent
	}
}

func readJSONOrExpectedFailure(t *testing.T, path string, target any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		expectedFailure(t, fmt.Sprintf("required file %s is unavailable: %v", path, err))
	}
	if err := json.Unmarshal(data, target); err != nil {
		expectedFailure(t, fmt.Sprintf("required file %s is invalid JSON: %v", path, err))
	}
}

func expectedFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "unselected"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, message)
}
