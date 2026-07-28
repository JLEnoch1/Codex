package supervisor

import (
	"errors"
	"sync"
)

// LifecycleStage is one deterministic worker-process lifecycle observation.
type LifecycleStage string

const (
	StageCreated  LifecycleStage = "CREATED"
	StageStarted  LifecycleStage = "STARTED"
	StageTermSent LifecycleStage = "TERM_SENT"
	StageKillSent LifecycleStage = "KILL_SENT"
	StageWaited   LifecycleStage = "WAITED"
	StageCleaned  LifecycleStage = "CLEANED"
)

// LifecycleEvent is ordered by a recorder-owned zero-based sequence.
type LifecycleEvent struct {
	Sequence uint64
	Stage    LifecycleStage
}

// ProcessRecord is an immutable lifecycle snapshot.
type ProcessRecord struct {
	Events []LifecycleEvent
}

// ProcessRecorder validates worker lifecycle order.
type ProcessRecorder struct {
	mu     sync.Mutex
	events []LifecycleEvent
}

// NewProcessRecorder begins with a deterministic CREATED event.
func NewProcessRecorder() *ProcessRecorder {
	return &ProcessRecorder{
		events: []LifecycleEvent{{Sequence: 0, Stage: StageCreated}},
	}
}

// Record appends one valid lifecycle transition.
func (r *ProcessRecorder) Record(stage LifecycleStage) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	previous := r.events[len(r.events)-1].Stage
	if !validLifecycleTransition(previous, stage) {
		return errors.New("invalid worker lifecycle transition")
	}
	r.events = append(r.events, LifecycleEvent{
		Sequence: uint64(len(r.events)),
		Stage:    stage,
	})
	return nil
}

// Snapshot returns a deep copy that later recording cannot mutate.
func (r *ProcessRecorder) Snapshot() ProcessRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	return ProcessRecord{Events: append([]LifecycleEvent(nil), r.events...)}
}

// CompletionClassification never treats forced termination or incomplete
// cleanup as successful analysis completion.
type CompletionClassification string

const (
	ProcessComplete   CompletionClassification = "COMPLETE"
	ProcessIncomplete CompletionClassification = "INCOMPLETE"
)

// ProcessResult is executor-neutral termination and cleanup telemetry.
type ProcessResult struct {
	ExitCode       *int
	Signal         *int
	TimedOut       bool
	OOMKilled      bool
	ForcedCleanup  bool
	Classification CompletionClassification
}

// ClassifyProcessResult fails closed for any signal, timeout, OOM, execution
// error, missing wait/cleanup, or nonzero exit.
func ClassifyProcessResult(
	result ProcessResult,
	record ProcessRecord,
	executeErr error,
) CompletionClassification {
	if executeErr != nil || result.TimedOut || result.OOMKilled ||
		result.ForcedCleanup || result.Signal != nil ||
		result.ExitCode == nil || *result.ExitCode != 0 ||
		!record.Has(StageWaited) || !record.Has(StageCleaned) {
		return ProcessIncomplete
	}
	return ProcessComplete
}

// Has reports whether a stage is present in the immutable snapshot.
func (record ProcessRecord) Has(stage LifecycleStage) bool {
	for _, event := range record.Events {
		if event.Stage == stage {
			return true
		}
	}
	return false
}

func validLifecycleTransition(previous, next LifecycleStage) bool {
	switch previous {
	case StageCreated:
		return next == StageStarted
	case StageStarted:
		return next == StageTermSent || next == StageKillSent || next == StageWaited
	case StageTermSent:
		return next == StageKillSent || next == StageWaited
	case StageKillSent:
		return next == StageWaited
	case StageWaited:
		return next == StageCleaned
	default:
		return false
	}
}
