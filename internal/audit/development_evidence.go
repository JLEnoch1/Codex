package audit

import (
	"encoding/json"
	"strings"
	"sync"

	"apk-source-sink/internal/contracts"
)

const redactedValue = "[REDACTED]"

// DevelopmentEvidenceInput contains development-only verification facts.
type DevelopmentEvidenceInput struct {
	Command       string
	Result        string
	BuildIdentity string
	Attributes    map[string]string
}

// DevelopmentEvidence is one ordered, redacted development verification
// record. It is never authoritative scan-summary state.
type DevelopmentEvidence struct {
	Command       string
	Result        string
	BuildIdentity string
	Sequence      uint64
	Identity      string
	Attributes    map[string]string
}

// DevelopmentEvidenceRecorder records ordered development evidence.
type DevelopmentEvidenceRecorder struct {
	mu   sync.Mutex
	next uint64
}

// NewDevelopmentEvidenceRecorder creates a recorder whose first sequence is 0.
func NewDevelopmentEvidenceRecorder() *DevelopmentEvidenceRecorder {
	return &DevelopmentEvidenceRecorder{}
}

// Record copies and redacts input before assigning sequence and identity.
func (r *DevelopmentEvidenceRecorder) Record(input DevelopmentEvidenceInput) DevelopmentEvidence {
	r.mu.Lock()
	defer r.mu.Unlock()

	record := DevelopmentEvidence{
		Command:       redactValue("", input.Command),
		Result:        redactValue("", input.Result),
		BuildIdentity: redactValue("build_identity", input.BuildIdentity),
		Sequence:      r.next,
		Attributes:    make(map[string]string, len(input.Attributes)),
	}
	for key, value := range input.Attributes {
		record.Attributes[key] = redactValue(key, value)
	}
	r.next++

	identityInput := struct {
		Command       string            `json:"command"`
		Result        string            `json:"result"`
		BuildIdentity string            `json:"build_identity"`
		Sequence      uint64            `json:"sequence"`
		Attributes    map[string]string `json:"attributes"`
	}{
		Command:       record.Command,
		Result:        record.Result,
		BuildIdentity: record.BuildIdentity,
		Sequence:      record.Sequence,
		Attributes:    record.Attributes,
	}
	raw, err := json.Marshal(identityInput)
	if err == nil {
		record.Identity, _ = contracts.StableIdentity("dev-evidence", raw, nil)
	}
	return record
}

func redactValue(key, value string) string {
	lowerKey := strings.ToLower(key)
	for _, fragment := range []string{
		"authorization",
		"credential",
		"password",
		"secret",
		"token",
		"apk_bytes",
		"raw_apk",
	} {
		if strings.Contains(lowerKey, fragment) {
			return redactedValue
		}
	}
	lowerValue := strings.ToLower(value)
	if strings.Contains(lowerValue, "bearer ") ||
		strings.Contains(value, "PK\x03\x04") {
		return redactedValue
	}
	return value
}
