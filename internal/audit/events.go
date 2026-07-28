package audit

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"apk-source-sink/internal/contracts"
)

// Phase is one bounded cli-event/v1 lifecycle phase.
type Phase string

const (
	PhaseRequest     Phase = "REQUEST"
	PhaseGate        Phase = "GATE"
	PhaseProfile     Phase = "PROFILE"
	PhaseAnalysis    Phase = "ANALYSIS"
	PhaseEvidence    Phase = "EVIDENCE"
	PhaseView        Phase = "VIEW"
	PhaseReport      Phase = "REPORT"
	PhasePublication Phase = "PUBLICATION"
	PhaseTerminal    Phase = "TERMINAL"
)

// CLIEvent is the structured DC-019 record. State is an observation of
// committed summary truth; this type deliberately exposes no summary mutator.
type CLIEvent struct {
	SchemaVersion string  `json:"schema_version"`
	Event         string  `json:"event"`
	RequestID     string  `json:"request_id"`
	ScanID        *string `json:"scan_id"`
	Phase         Phase   `json:"phase"`
	Timestamp     string  `json:"timestamp"`
	Sequence      uint64  `json:"sequence"`
	State         *string `json:"state"`
	ReasonCode    *string `json:"reason_code"`
}

// CLIEventInput contains caller-owned event facts. Recorder-owned timestamp and
// sequence values cannot be overridden by callers.
type CLIEventInput struct {
	Event      string
	ScanID     *string
	Phase      Phase
	State      *string
	ReasonCode *string
}

// CLIEventRecorder assigns one monotonic sequence to each validated event.
type CLIEventRecorder struct {
	mu        sync.Mutex
	requestID string
	next      uint64
	now       func() time.Time
}

// NewCLIEventRecorder creates a local recorder for one request.
func NewCLIEventRecorder(requestID string, now func() time.Time) (*CLIEventRecorder, error) {
	if requestID == "" {
		return nil, errors.New("request ID is required")
	}
	if now == nil {
		now = time.Now
	}
	return &CLIEventRecorder{requestID: requestID, now: now}, nil
}

// Record returns a schema-validated local event without any authority to
// change a coordinator or committed bundle summary.
func (r *CLIEventRecorder) Record(input CLIEventInput) (CLIEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	event := CLIEvent{
		SchemaVersion: "cli-event/v1",
		Event:         input.Event,
		RequestID:     r.requestID,
		ScanID:        cloneString(input.ScanID),
		Phase:         input.Phase,
		Timestamp:     r.now().UTC().Format(time.RFC3339Nano),
		Sequence:      r.next,
		State:         cloneString(input.State),
		ReasonCode:    cloneString(input.ReasonCode),
	}
	raw, err := json.Marshal(event)
	if err != nil {
		return CLIEvent{}, err
	}
	if err := contracts.ValidateContract("DC-019", raw); err != nil {
		return CLIEvent{}, err
	}
	r.next++
	return event, nil
}

// Identity returns a deterministic event identity excluding only the
// wall-clock timestamp.
func (e CLIEvent) Identity() (string, error) {
	raw, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	return contracts.StableIdentity(
		"event",
		raw,
		contracts.SelectSemanticFields(
			"schema_version",
			"event",
			"request_id",
			"scan_id",
			"phase",
			"sequence",
			"state",
			"reason_code",
		),
	)
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
