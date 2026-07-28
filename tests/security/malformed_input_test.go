package security_test

import (
	"errors"
	"strings"
	"testing"

	"apk-source-sink/internal/contracts"
)

func TestSEC006MalformedAndUnboundedJSON(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
		want error
	}{
		{"malformed", []byte(`{"path":`), contracts.ErrMalformedJSON},
		{"duplicate key", []byte(`{"path":"one","path":"two"}`), contracts.ErrDuplicateKey},
		{"unbounded document", []byte(`{"data":"` + strings.Repeat("x", 16<<20) + `"}`), contracts.ErrContractTooLarge},
		{"unbounded nesting", []byte(strings.Repeat("[", 33) + strings.Repeat("]", 33)), contracts.ErrJSONDepth},
		{"unbounded string", []byte(`{"data":"` + strings.Repeat("x", (1<<20)+1) + `"}`), contracts.ErrJSONString},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if _, err := contracts.ParseStrictJSON(item.raw); !errors.Is(err, item.want) {
				t.Fatalf(
					"EXPECTED_ASSERTION_FAILURE:SEC-006: %s input returned %v instead of %v",
					item.name,
					err,
					item.want,
				)
			}
		})
	}
}
