package integration_test

import (
	"os"
	"strings"
	"testing"
)

type requestGateIntegrationOracle struct {
	name              string
	exitCode          int
	reason            string
	scanID            string
	workerOperations  []string
	findingCount      *int
	preexistingChange bool
}

func TestRequestGate_requestgateIT001CLIRejectionMatrix(t *testing.T) {
	assertRequestGateIntegrationOracles(t)
	expectedIntegrationRequestGateFailure(t, "IT-001 real CLI request gate is not implemented")
}

func TestInspectionIsNotAnalysis(t *testing.T) {
	operations := []string{"INSPECT"}
	if len(operations) != 1 || operations[0] != "INSPECT" {
		t.Fatal("pre-authorization fixture permits an analysis operation")
	}
	expectedIntegrationRequestGateFailure(t, "isolated INSPECT request and response validation are not implemented")
}

func TestRequestRejectionHasNoScan(t *testing.T) {
	assertRequestGateIntegrationOracles(t)
	expectedIntegrationRequestGateFailure(t, "coordinator rejection without scan creation is not implemented")
}

func assertRequestGateIntegrationOracles(t *testing.T) {
	t.Helper()
	cases := []requestGateIntegrationOracle{
		{name: "missing authorization", exitCode: 2, reason: "AUTH_REQUIRED"},
		{name: "expired authorization", exitCode: 2, reason: "AUTH_EXPIRED"},
		{name: "out of scope", exitCode: 2, reason: "AUTH_SCOPE_MISMATCH"},
		{name: "artifact mismatch", exitCode: 2, reason: "AUTH_ARTIFACT_MISMATCH"},
		{name: "missing allowlist", exitCode: 2, reason: "INPUT_ALLOWLIST_REQUIRED"},
		{name: "non-empty output", exitCode: 2, reason: "INPUT_OUTPUT_NOT_EMPTY"},
	}
	for _, item := range cases {
		if item.exitCode != 2 || item.reason == "" || item.scanID != "" ||
			len(item.workerOperations) != 0 || item.findingCount != nil ||
			item.preexistingChange {
			t.Fatalf("%s lacks a fail-closed CLI oracle", item.name)
		}
	}
}

func expectedIntegrationRequestGateFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "request-gate"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, strings.TrimSpace(message))
}
