package audit

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestOPT005DevelopmentEvidenceIsCompleteRedactedAndOrdered(t *testing.T) {
	recorder := NewDevelopmentEvidenceRecorder()
	first := recorder.Record(DevelopmentEvidenceInput{
		Command:       "make test-operational TEST=OPT-005",
		Result:        "exit=0",
		BuildIdentity: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Attributes: map[string]string{
			"authorization": "Bearer operator-secret",
			"apk_bytes":     "PK\x03\x04raw-apk-content",
			"artifact":      "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		},
	})
	second := recorder.Record(DevelopmentEvidenceInput{
		Command:       "make acceptance-verify",
		Result:        "exit=0",
		BuildIdentity: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	})

	if first.Command == "" || first.Result == "" || first.BuildIdentity == "" {
		expectedOPT005Failure(t, "development evidence omits command, result, or build identity")
	}
	if first.Sequence != 0 || second.Sequence != 1 {
		expectedOPT005Failure(t, fmt.Sprintf("event sequence is not monotonic: %d then %d", first.Sequence, second.Sequence))
	}

	rendered := fmt.Sprintf("%+v", first)
	for _, secret := range []string{"operator-secret", "raw-apk-content", "PK\x03\x04"} {
		if strings.Contains(rendered, secret) {
			expectedOPT005Failure(t, "development evidence contains credentials or raw APK bytes")
		}
	}
	if first.Attributes["artifact"] == "" {
		expectedOPT005Failure(t, "redaction removed the safe artifact identity")
	}
}

func TestOPT005CLIEventsAreStructuredOrderedAndNonAuthoritative(t *testing.T) {
	now := time.Date(2026, 7, 27, 7, 55, 0, 0, time.UTC)
	recorder, err := NewCLIEventRecorder("req:request-0001", func() time.Time {
		return now
	})
	if err != nil {
		expectedOPT005Failure(t, "CLI event recorder rejected a valid request ID")
	}
	first, err := recorder.Record(CLIEventInput{
		Event: "request_received",
		Phase: PhaseRequest,
	})
	if err != nil {
		expectedOPT005Failure(t, "valid structured request event failed DC-019")
	}
	state := "REQUEST_REJECTED"
	reason := "AUTH_REQUIRED"
	second, err := recorder.Record(CLIEventInput{
		Event:      "request_rejected",
		Phase:      PhaseTerminal,
		State:      &state,
		ReasonCode: &reason,
	})
	if err != nil || first.Sequence != 0 || second.Sequence != 1 {
		expectedOPT005Failure(t, "CLI event sequence is not monotonic")
	}

	firstIdentity, err := first.Identity()
	if err != nil {
		expectedOPT005Failure(t, "CLI event identity could not be computed")
	}
	first.Timestamp = now.Add(time.Hour).Format(time.RFC3339Nano)
	replayedIdentity, err := first.Identity()
	if err != nil || replayedIdentity != firstIdentity {
		expectedOPT005Failure(t, "wall-clock telemetry changed CLI event identity")
	}

	scanID := "scan:accepted-0001"
	if _, err := recorder.Record(CLIEventInput{
		Event:      "request_rejected",
		ScanID:     &scanID,
		Phase:      PhaseTerminal,
		State:      &state,
		ReasonCode: &reason,
	}); err == nil {
		expectedOPT005Failure(t, "pre-scan rejection was allowed to claim a scan identity")
	}
}

func expectedOPT005Failure(t *testing.T, message string) {
	t.Helper()
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:OPT-005: %s", message)
}
