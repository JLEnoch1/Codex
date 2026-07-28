package gate

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type requestGateUnitOracle struct {
	name          string
	reason        string
	accepted      bool
	scanCreated   bool
	analysisStart bool
	finding       bool
}

func TestRequestGate_requestgateUnitMatrix(t *testing.T) {
	assertRequestGateUnitOracles(t)
	expectedRequestGateFailure(t, "request authorization, allowlist, streaming identity, and output gates are not implemented")
}

func TestUT002AuthorizationTimeScopeAndArtifactMatrix(t *testing.T) {
	assertRequestGateUnitOracles(t)
	expectedRequestGateFailure(t, "UT-002 authorization evaluator is not implemented")
}

func TestUT003AllowlistSemantics(t *testing.T) {
	cases := []struct {
		name     string
		supplied bool
		domains  []string
		explicit bool
		accept   bool
	}{
		{"missing", false, nil, false, false},
		{"purported empty", true, []string{}, false, false},
		{"explicit empty", true, []string{}, true, true},
		{"normalized domains", true, []string{"allowed.example"}, false, true},
		{"URL rejected", true, []string{"https://allowed.example/path"}, false, false},
	}
	if len(cases) != 5 || cases[0].accept == cases[2].accept {
		t.Fatal("UT-003 does not distinguish missing from explicit-empty allowlists")
	}
	expectedRequestGateFailure(t, "UT-003 normalized allowlist parser is not implemented")
}

func TestStreamingArtifactIdentity(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "fixtures", "request-gate")
	before, err := os.ReadFile(filepath.Join(root, "authorized.apk"))
	if err != nil {
		t.Fatal(err)
	}
	identity, err := IdentifyArtifact(root, "authorized.apk")
	if err != nil {
		t.Fatal(err)
	}
	if identity.SHA256 != "sha256:8c2d7b12c2ba7648c56e8ed1a57f2ef83352167a74ce4722f0039f6f2ae26c98" ||
		identity.SizeBytes != int64(len(before)) {
		t.Fatal("streaming identity does not match the frozen APK")
	}
	after, err := os.ReadFile(filepath.Join(root, "authorized.apk"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("artifact identity mutated the submitted APK")
	}

	invalidRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(invalidRoot, "directory.apk"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := IdentifyArtifact(invalidRoot, "directory.apk"); err == nil {
		t.Fatal("directory was accepted as an APK")
	}
	oversized := filepath.Join(invalidRoot, "oversized.apk")
	file, err := os.OpenFile(oversized, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o400)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(MaxAPKBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := IdentifyArtifact(invalidRoot, "oversized.apk"); err == nil {
		t.Fatal("oversized APK was streamed")
	}
}

func TestOutputEligibility(t *testing.T) {
	oracles := []struct {
		name     string
		eligible bool
	}{
		{"absent", true},
		{"existing empty", true},
		{"non-empty", false},
		{"symlink", false},
		{"concurrently claimed", false},
	}
	if !oracles[0].eligible || !oracles[1].eligible || oracles[2].eligible {
		t.Fatal("output oracle narrows one accepted form or accepts non-empty output")
	}
	expectedRequestGateFailure(t, "trusted-parent exclusive output eligibility is not implemented")
}

func assertRequestGateUnitOracles(t *testing.T) {
	t.Helper()
	cases := []requestGateUnitOracle{
		{name: "authorized", accepted: true},
		{name: "missing", reason: "AUTH_REQUIRED"},
		{name: "expired", reason: "AUTH_EXPIRED"},
		{name: "out of scope", reason: "AUTH_SCOPE_MISMATCH"},
		{name: "artifact mismatch", reason: "AUTH_ARTIFACT_MISMATCH"},
	}
	for _, item := range cases {
		if item.accepted {
			if item.reason != "" {
				t.Fatalf("%s accepted oracle carries a rejection reason", item.name)
			}
			continue
		}
		if item.reason == "" || item.scanCreated || item.analysisStart || item.finding {
			t.Fatalf("%s rejection oracle permits scan, analysis, or Finding", item.name)
		}
	}
}

func expectedRequestGateFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "request-gate"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, strings.TrimSpace(message))
}
