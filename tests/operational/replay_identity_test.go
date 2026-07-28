package operational_test

import (
	"os"
	"testing"

	"apk-source-sink/internal/contracts"
)

func TestOPT004ThreeRunReplayIdentity(t *testing.T) {
	runs := [][]byte{
		[]byte(`{"artifact":"sha256:aaa","profile":"sha256:bbb","rule":"fixed","telemetry":{"run_id":"one","started_at":"2026-07-27T00:00:00Z"}}`),
		[]byte(`{"telemetry":{"started_at":"2026-07-27T00:01:00Z","run_id":"two"},"rule":"fixed","profile":"sha256:bbb","artifact":"sha256:aaa"}`),
		[]byte(`{"profile":"sha256:bbb","artifact":"sha256:aaa","telemetry":{"run_id":"three","started_at":"2026-07-27T00:02:00Z"},"rule":"fixed"}`),
	}

	var baseline string
	for index, run := range runs {
		identity, err := contracts.CanonicalSHA256(run, "artifact", "profile", "rule")
		if err != nil {
			expectedReplayFailure(t, "canonical replay identity is not implemented")
		}
		if index == 0 {
			baseline = identity
		} else if identity != baseline {
			expectedReplayFailure(t, "three equivalent semantic runs have different identities")
		}
	}

	changed, err := contracts.CanonicalSHA256(
		[]byte(`{"artifact":"sha256:changed","profile":"sha256:bbb","rule":"fixed","telemetry":{"run_id":"four"}}`),
		"artifact",
		"profile",
		"rule",
	)
	if err != nil || changed == baseline {
		expectedReplayFailure(t, "semantic artifact change did not change replay identity")
	}
}

func expectedReplayFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "OPT-004"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, message)
}
