package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cyberphone/json-canonicalization/go/src/webpki.org/jsoncanonicalizer"
)

var (
	// ErrDuplicateKey identifies an object whose key appears more than once.
	ErrDuplicateKey = errors.New("duplicate JSON object key")
	// ErrUnsafeNumber identifies a number that cannot be represented under the accepted profile.
	ErrUnsafeNumber = errors.New("unsafe JSON number")
	// ErrInvalidUnicode identifies invalid UTF-8 or an invalid Unicode scalar value.
	ErrInvalidUnicode = errors.New("invalid JSON Unicode")
)

// SemanticSelector removes run-specific or presentation-only values before an
// identity is computed. Selectors must return JSON-compatible values.
type SemanticSelector func(map[string]any) (any, error)

// SelectSemanticFields builds a selector for an explicit set of top-level
// contract fields. A missing or duplicate selector field is a configuration
// error rather than an invitation to silently change identity semantics.
func SelectSemanticFields(fields ...string) SemanticSelector {
	selectedFields := append([]string(nil), fields...)
	return func(object map[string]any) (any, error) {
		selected := make(map[string]any, len(selectedFields))
		for _, field := range selectedFields {
			if field == "" {
				return nil, errors.New("semantic field name is empty")
			}
			if _, duplicate := selected[field]; duplicate {
				return nil, fmt.Errorf("semantic field %q is selected more than once", field)
			}
			fieldValue, exists := object[field]
			if !exists {
				return nil, fmt.Errorf("semantic field %q is absent", field)
			}
			selected[field] = fieldValue
		}
		return selected, nil
	}
}

// CanonicalJSON strictly parses raw, applies the optional semantic selector,
// and returns RFC 8785 canonical bytes.
func CanonicalJSON(raw []byte, selector SemanticSelector) ([]byte, error) {
	value, err := ParseStrictJSON(raw)
	if err != nil {
		return nil, err
	}
	if selector != nil {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, errors.New("semantic-field selection requires a JSON object")
		}
		value, err = selector(object)
		if err != nil {
			return nil, err
		}
	}
	normalized, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	canonical, err := jsoncanonicalizer.Transform(normalized)
	if err != nil {
		return nil, fmt.Errorf("RFC 8785 canonicalization: %w", err)
	}
	return canonical, nil
}

// CanonicalSHA256 returns the RFC 8785 SHA-256 identity after selecting only the named
// semantic top-level fields. An empty field list selects the complete value.
func CanonicalSHA256(raw []byte, semanticFields ...string) (string, error) {
	var selector SemanticSelector
	if len(semanticFields) > 0 {
		selector = SelectSemanticFields(semanticFields...)
	}
	canonical, err := CanonicalJSON(raw, selector)
	if err != nil {
		return "", err
	}
	return SHA256Digest(canonical), nil
}

// SHA256Digest hashes canonical bytes using the contract digest representation.
func SHA256Digest(canonical []byte) string {
	digest := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(digest[:])
}

// StableIdentity returns a contract-prefixed identity from canonical semantic
// content, for example "finding:<64 lowercase hexadecimal characters>".
func StableIdentity(prefix string, raw []byte, selector SemanticSelector) (string, error) {
	if !validIdentityPrefix(prefix) {
		return "", fmt.Errorf("invalid stable identity prefix %q", prefix)
	}
	canonical, err := CanonicalJSON(raw, selector)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(canonical)
	return prefix + ":" + hex.EncodeToString(digest[:]), nil
}

func validIdentityPrefix(prefix string) bool {
	if prefix == "" || prefix[0] < 'a' || prefix[0] > 'z' {
		return false
	}
	for _, character := range prefix[1:] {
		if (character < 'a' || character > 'z') &&
			(character < '0' || character > '9') &&
			character != '-' {
			return false
		}
	}
	return !strings.Contains(prefix, ":")
}
