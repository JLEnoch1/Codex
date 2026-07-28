package contracts

import (
	"errors"
	"os"
	"testing"
)

func TestUT001CanonicalIdentityVectors(t *testing.T) {
	t.Run("RFC 8785 ordering and known hash", func(t *testing.T) {
		first, err := CanonicalSHA256([]byte(`{"b":2,"a":1}`))
		if err != nil {
			expectedCanonicalFailure(t, "canonicalization is not implemented")
		}
		second, err := CanonicalSHA256([]byte("{\n  \"a\": 1, \"b\": 2\n}"))
		if err != nil || first != second {
			expectedCanonicalFailure(t, "semantic-equivalent objects have different identities")
		}
		const expected = "sha256:43258cff783fe7036d8a43033f830adfc60ec037382473548ac742b888292777"
		if first != expected {
			expectedCanonicalFailure(t, "canonical bytes do not match the known SHA-256 vector")
		}
	})

	t.Run("semantic fields exclude telemetry", func(t *testing.T) {
		one := []byte(`{"artifact":"sha256:aaa","rule":"fixed","telemetry":{"run_id":"one","elapsed_ms":1}}`)
		two := []byte(`{"telemetry":{"elapsed_ms":999,"run_id":"two"},"rule":"fixed","artifact":"sha256:aaa"}`)
		first, err := CanonicalSHA256(one, "artifact", "rule")
		if err != nil {
			expectedCanonicalFailure(t, "semantic-field selection is not implemented")
		}
		second, err := CanonicalSHA256(two, "artifact", "rule")
		if err != nil || first != second {
			expectedCanonicalFailure(t, "run-specific telemetry changed semantic identity")
		}
		changed, err := CanonicalSHA256(
			[]byte(`{"artifact":"sha256:aaa","rule":"different","telemetry":{"run_id":"one"}}`),
			"artifact",
			"rule",
		)
		if err != nil || changed == first {
			expectedCanonicalFailure(t, "a semantic rule change did not change identity")
		}

		selector := SelectSemanticFields("artifact", "rule")
		firstID, err := StableIdentity("finding", one, selector)
		if err != nil {
			expectedCanonicalFailure(t, "stable identity primitive rejected semantic content")
		}
		secondID, err := StableIdentity("finding", two, selector)
		if err != nil || firstID != secondID {
			expectedCanonicalFailure(t, "semantic selector hook included run-specific telemetry")
		}
		if len(firstID) != len("finding:")+64 || firstID[:len("finding:")] != "finding:" {
			expectedCanonicalFailure(t, "stable identity has the wrong contract prefix or digest length")
		}
	})

	negative := []struct {
		name string
		raw  []byte
		want error
	}{
		{"duplicate key", []byte(`{"artifact":"one","artifact":"two"}`), ErrDuplicateKey},
		{"unsafe integer", []byte(`{"number":9007199254740992}`), ErrUnsafeNumber},
		{"invalid Unicode", []byte{0x7b, 0x22, 0x78, 0x22, 0x3a, 0x22, 0xff, 0x22, 0x7d}, ErrInvalidUnicode},
	}
	for _, vector := range negative {
		t.Run(vector.name, func(t *testing.T) {
			if _, err := CanonicalSHA256(vector.raw); !errors.Is(err, vector.want) {
				expectedCanonicalFailure(t, "strict negative vector returned the wrong error")
			}
		})
	}
}

func expectedCanonicalFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "UT-001"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, message)
}
