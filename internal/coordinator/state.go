package coordinator

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
)

// RequestState is deliberately distinct from accepted-scan terminal state.
type RequestState string

const (
	RequestReceived RequestState = "REQUEST_RECEIVED"
	RequestRejected RequestState = "REQUEST_REJECTED"
	ScanAccepted    RequestState = "SCAN_ACCEPTED"
)

// ScanState is one terminal state for an accepted scan.
type ScanState string

const (
	CompleteFindings        ScanState = "COMPLETE_FINDINGS"
	CompleteNoTargetFinding ScanState = "COMPLETE_NO_TARGET_FINDING"
	Unsupported             ScanState = "UNSUPPORTED"
	Incomplete              ScanState = "INCOMPLETE"
)

// FailureClass distinguishes incomplete outcome ownership.
type FailureClass string

const (
	EnvironmentFailure     FailureClass = "ENVIRONMENT"
	AnalysisFailure        FailureClass = "ANALYSIS"
	ProductInternalFailure FailureClass = "PRODUCT_INTERNAL"
)

// TerminalResult describes either a rejected request or one accepted-scan outcome.
type TerminalResult struct {
	RequestState RequestState
	ScanState    ScanState
	ExitCode     int
	FindingCount *int
	ReasonCode   string
	FailureClass FailureClass
	ScanID       string
}

var scanSequence atomic.Uint64

// NewRequestRejection produces a terminal request result without creating an
// accepted-scan identity or scan state.
func NewRequestRejection(reason string) (TerminalResult, error) {
	if err := validateReason(reason); err != nil {
		return TerminalResult{}, err
	}
	return TerminalResult{
		RequestState: RequestRejected,
		ExitCode:     2,
		ReasonCode:   reason,
	}, nil
}

// NewAcceptedScanResult enforces the accepted state/count/exit/reason matrix.
func NewAcceptedScanResult(
	state ScanState,
	findingCount *int,
	reason string,
	failureClass FailureClass,
	completionProof bool,
) (TerminalResult, error) {
	exitCode, err := validateAcceptedResult(
		state,
		findingCount,
		reason,
		failureClass,
		completionProof,
	)
	if err != nil {
		return TerminalResult{}, err
	}
	var countCopy *int
	if findingCount != nil {
		value := *findingCount
		countCopy = &value
	}
	return TerminalResult{
		RequestState: ScanAccepted,
		ScanState:    state,
		ExitCode:     exitCode,
		FindingCount: countCopy,
		ReasonCode:   reason,
		FailureClass: failureClass,
		ScanID:       nextScanID(),
	}, nil
}

// TransitionForReason maps stable reason ownership to the exact lifecycle
// boundary without converting request rejection into an accepted scan.
func TransitionForReason(reason string) (TerminalResult, error) {
	switch reason {
	case "AUTHORIZATION_MISSING":
		return NewRequestRejection(reason)
	case "PROFILE_UNSUPPORTED":
		return NewAcceptedScanResult(Unsupported, nil, reason, "", false)
	case "ENVIRONMENT_ISOLATION_FAILED":
		return NewAcceptedScanResult(Incomplete, nil, reason, EnvironmentFailure, false)
	case "ANALYSIS_FATAL_OUTPUT":
		return NewAcceptedScanResult(Incomplete, nil, reason, AnalysisFailure, false)
	case "PUBLICATION_FAILED":
		return NewAcceptedScanResult(Incomplete, nil, reason, ProductInternalFailure, false)
	default:
		return TerminalResult{}, fmt.Errorf("unknown lifecycle reason %q", reason)
	}
}

func validateAcceptedResult(
	state ScanState,
	findingCount *int,
	reason string,
	failureClass FailureClass,
	completionProof bool,
) (int, error) {
	switch state {
	case CompleteFindings:
		if findingCount == nil || *findingCount <= 0 || !completionProof ||
			reason != "" || failureClass != "" {
			return 0, errors.New("complete findings requires positive count and completion proof")
		}
		return 0, nil
	case CompleteNoTargetFinding:
		if findingCount == nil || *findingCount != 0 || !completionProof ||
			reason != "" || failureClass != "" {
			return 0, errors.New("complete empty requires zero count and completion proof")
		}
		return 0, nil
	case Unsupported:
		if findingCount != nil || completionProof || failureClass != "" {
			return 0, errors.New("unsupported cannot carry a count, proof, or failure class")
		}
		if err := validateReason(reason); err != nil {
			return 0, err
		}
		return 3, nil
	case Incomplete:
		if findingCount != nil || completionProof || !validFailureClass(failureClass) {
			return 0, errors.New("incomplete requires null count and an owned failure class")
		}
		if err := validateReason(reason); err != nil {
			return 0, err
		}
		return 4, nil
	default:
		return 0, fmt.Errorf("unknown accepted scan state %q", state)
	}
}

func validateReason(reason string) error {
	if reason == "" || strings.TrimSpace(reason) != reason {
		return errors.New("stable reason code is required")
	}
	for _, character := range reason {
		if (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') &&
			character != '_' {
			return fmt.Errorf("invalid stable reason code %q", reason)
		}
	}
	return nil
}

func validFailureClass(class FailureClass) bool {
	return class == EnvironmentFailure ||
		class == AnalysisFailure ||
		class == ProductInternalFailure
}

func nextScanID() string {
	return fmt.Sprintf("scan:local-%08x", scanSequence.Add(1))
}
