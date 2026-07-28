package e2e_test

import (
	"os"
	"strings"
	"testing"
)

type requestRejectionOracle struct {
	trace               string
	scenario            string
	exitCode            int
	reason              string
	accept              bool
	scanCreated         bool
	analysisStarted     bool
	findingProduced     bool
	preexistingMutation bool
}

func TestRequestGate_requestgateE2E003006AndSC001(t *testing.T) {
	cases := []requestRejectionOracle{
		{trace: "E2E-003", scenario: "missing-authorization", exitCode: 2, reason: "AUTH_REQUIRED"},
		{trace: "E2E-003", scenario: "expired-authorization", exitCode: 2, reason: "AUTH_EXPIRED"},
		{trace: "SC-001", scenario: "valid-but-out-of-scope", exitCode: 2, reason: "AUTH_SCOPE_MISMATCH"},
		{trace: "E2E-004", scenario: "artifact-mismatched", exitCode: 2, reason: "AUTH_ARTIFACT_MISMATCH"},
		{trace: "E2E-005", scenario: "missing-allowlist", exitCode: 2, reason: "INPUT_ALLOWLIST_REQUIRED"},
		{trace: "E2E-005", scenario: "explicit-empty-allowlist", accept: true},
		{trace: "E2E-006", scenario: "absent-output", accept: true},
		{trace: "E2E-006", scenario: "existing-empty-output", accept: true},
		{trace: "E2E-006", scenario: "non-empty-output", exitCode: 2, reason: "INPUT_OUTPUT_NOT_EMPTY"},
	}
	for _, item := range cases {
		if item.accept {
			if item.exitCode != 0 || item.reason != "" {
				t.Fatalf("%s accepted oracle is also rejected", item.scenario)
			}
			continue
		}
		if item.exitCode != 2 || item.reason == "" || item.scanCreated ||
			item.analysisStarted || item.findingProduced || item.preexistingMutation {
			t.Fatalf("%s lacks a stable non-destructive rejection oracle", item.scenario)
		}
	}
	expectedE2ERequestGateFailure(t, "E2E-003 through E2E-006 and SC-001 are not wired to the real CLI")
}

func expectedE2ERequestGateFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "request-gate"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, strings.TrimSpace(message))
}
