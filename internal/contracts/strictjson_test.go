package contracts

import (
	"errors"
	"strings"
	"testing"
)

func TestUT001StrictJSONBoundsAndTrailingData(t *testing.T) {
	deep := strings.Repeat("[", MaxJSONDepth+1) + "0" + strings.Repeat("]", MaxJSONDepth+1)
	largeArray := "[" + strings.Repeat("0,", MaxArrayElements) + "0]"
	largeObjectParts := make([]string, MaxObjectProperties+1)
	for index := range largeObjectParts {
		largeObjectParts[index] = `"` + decimalForTest(index) + `":0`
	}
	largeObject := "{" + strings.Join(largeObjectParts, ",") + "}"

	vectors := []struct {
		name string
		raw  []byte
		want error
	}{
		{"document size", make([]byte, MaxContractBytes+1), ErrContractTooLarge},
		{"nesting depth", []byte(deep), ErrJSONDepth},
		{"array elements", []byte(largeArray), ErrJSONCollection},
		{"object properties", []byte(largeObject), ErrJSONCollection},
		{"string bytes", []byte(`"` + strings.Repeat("x", MaxJSONStringBytes+1) + `"`), ErrJSONString},
		{"trailing document", []byte(`{"a":1}{"b":2}`), ErrTrailingData},
		{"unpaired surrogate", []byte(`{"text":"\ud800"}`), ErrInvalidUnicode},
	}
	for _, vector := range vectors {
		t.Run(vector.name, func(t *testing.T) {
			if _, err := ParseStrictJSON(vector.raw); !errors.Is(err, vector.want) {
				t.Fatalf("got %v, want %v", err, vector.want)
			}
		})
	}
}

func decimalForTest(value int) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	position := len(digits)
	for value > 0 {
		position--
		digits[position] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[position:])
}
