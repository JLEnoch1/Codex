package coordinator

import "testing"

func TestUT005RequestAndAcceptedScanOutcomeMatrices(t *testing.T) {
	rejected, err := NewRequestRejection("AUTHORIZATION_MISSING")
	if err != nil {
		expectedUT005Failure(t, "request rejection constructor is not implemented")
	}
	if rejected.RequestState != RequestRejected || rejected.ScanState != "" ||
		rejected.ScanID != "" || rejected.FindingCount != nil || rejected.ExitCode != 2 ||
		rejected.ReasonCode == "" {
		expectedUT005Failure(t, "request rejection was represented as an accepted-scan state")
	}

	positive := 2
	zero := 0
	valid := []struct {
		name         string
		state        ScanState
		count        *int
		reason       string
		failureClass FailureClass
		completion   bool
		wantExit     int
		wantNilCount bool
	}{
		{"findings", CompleteFindings, &positive, "", "", true, 0, false},
		{"explicit empty", CompleteNoTargetFinding, &zero, "", "", true, 0, false},
		{"unsupported", Unsupported, nil, "PROFILE_UNSUPPORTED", "", false, 3, true},
		{"environment incomplete", Incomplete, nil, "ENVIRONMENT_ISOLATION_FAILED", EnvironmentFailure, false, 4, true},
		{"analysis incomplete", Incomplete, nil, "ANALYSIS_FATAL_OUTPUT", AnalysisFailure, false, 4, true},
		{"publication incomplete", Incomplete, nil, "PUBLICATION_FAILED", ProductInternalFailure, false, 4, true},
	}
	for _, item := range valid {
		t.Run(item.name, func(t *testing.T) {
			got, err := NewAcceptedScanResult(
				item.state,
				item.count,
				item.reason,
				item.failureClass,
				item.completion,
			)
			if err != nil {
				expectedUT005Failure(t, "valid accepted-scan matrix entry was rejected")
			}
			if got.RequestState != ScanAccepted || got.ScanState != item.state ||
				got.ScanID == "" || got.ExitCode != item.wantExit ||
				(got.FindingCount == nil) != item.wantNilCount {
				expectedUT005Failure(t, "state/count/exit tuple differs from the accepted matrix")
			}
		})
	}

	invalid := []struct {
		name         string
		state        ScanState
		count        *int
		reason       string
		failureClass FailureClass
		completion   bool
	}{
		{"empty without proof", CompleteNoTargetFinding, &zero, "", "", false},
		{"unsupported count zero", Unsupported, &zero, "PROFILE_UNSUPPORTED", "", false},
		{"incomplete count zero", Incomplete, &zero, "ANALYSIS_FAILED", AnalysisFailure, false},
		{"unsupported without reason", Unsupported, nil, "", "", false},
		{"incomplete without reason", Incomplete, nil, "", AnalysisFailure, false},
	}
	for _, item := range invalid {
		t.Run(item.name, func(t *testing.T) {
			if _, err := NewAcceptedScanResult(
				item.state,
				item.count,
				item.reason,
				item.failureClass,
				item.completion,
			); err == nil {
				expectedUT005Failure(t, "invalid state/count/reason transition was accepted")
			}
		})
	}
}

func TestUT005StableReasonTransitionMatrix(t *testing.T) {
	matrix := []struct {
		reason       string
		requestState RequestState
		scanState    ScanState
		failureClass FailureClass
	}{
		{"AUTHORIZATION_MISSING", RequestRejected, "", ""},
		{"PROFILE_UNSUPPORTED", ScanAccepted, Unsupported, ""},
		{"ENVIRONMENT_ISOLATION_FAILED", ScanAccepted, Incomplete, EnvironmentFailure},
		{"ANALYSIS_FATAL_OUTPUT", ScanAccepted, Incomplete, AnalysisFailure},
		{"PUBLICATION_FAILED", ScanAccepted, Incomplete, ProductInternalFailure},
	}
	for _, item := range matrix {
		got, err := TransitionForReason(item.reason)
		if err != nil || got.RequestState != item.requestState || got.ScanState != item.scanState ||
			got.FailureClass != item.failureClass || got.ReasonCode != item.reason {
			expectedUT005Failure(t, "stable reason did not map to its exact lifecycle transition")
		}
	}
}

func expectedUT005Failure(t *testing.T, message string) {
	t.Helper()
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:UT-005: %s", message)
}
