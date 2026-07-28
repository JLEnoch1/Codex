package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"apk-source-sink/internal/contracts"
)

const (
	// RequestRejectedExit is the only exit code for pre-scan input rejection.
	RequestRejectedExit = 2
	// InvalidRequestReason is stable for command-shape and scan-request failures.
	InvalidRequestReason = "INPUT_REQUEST_INVALID"
)

// ScanArguments is the exact user-visible five-reference scan command.
type ScanArguments struct {
	APKRef           string
	AuthorizationRef string
	AllowDomainsRef  string
	ProfileRef       string
	OutputRef        string
}

// ScanRequest is the DC-001 producer model.
type ScanRequest struct {
	SchemaVersion    string `json:"schema_version"`
	RequestID        string `json:"request_id"`
	APKRef           string `json:"apk_ref"`
	AuthorizationRef string `json:"authorization_ref"`
	AllowDomainsRef  string `json:"allow_domains_ref"`
	ProfileRef       string `json:"profile_ref"`
	OutputRef        string `json:"output_ref"`
	ReceivedAt       string `json:"received_at"`
}

// RejectionOutput is the stable pre-scan operator output.
type RejectionOutput struct {
	State      string `json:"state"`
	ReasonCode string `json:"reason_code"`
	ExitCode   int    `json:"exit_code"`
}

// ParseScanArguments accepts only:
// scan <apk> <authorization> <allowed-domains> <profile> <output>.
func ParseScanArguments(arguments []string) (ScanArguments, error) {
	if len(arguments) != 6 || arguments[0] != "scan" {
		return ScanArguments{}, errors.New(
			"usage: apk-source-sink scan <apk> <authorization> <allowed-domains> <profile> <output>",
		)
	}
	parsed := ScanArguments{
		APKRef:           arguments[1],
		AuthorizationRef: arguments[2],
		AllowDomainsRef:  arguments[3],
		ProfileRef:       arguments[4],
		OutputRef:        arguments[5],
	}
	values := []string{
		parsed.APKRef,
		parsed.AuthorizationRef,
		parsed.AllowDomainsRef,
		parsed.ProfileRef,
		parsed.OutputRef,
	}
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if value == "" {
			return ScanArguments{}, errors.New("all five scan references are required")
		}
		if seen[value] {
			return ScanArguments{}, errors.New("the five scan references must be distinct")
		}
		seen[value] = true
	}
	return parsed, nil
}

// NewScanRequest produces and contract-validates scan-request/v1.
func NewScanRequest(arguments ScanArguments, receivedAt time.Time) (ScanRequest, error) {
	if receivedAt.IsZero() {
		return ScanRequest{}, errors.New("request receipt time is required")
	}
	request := ScanRequest{
		SchemaVersion:    "scan-request/v1",
		RequestID:        requestIdentity(arguments, receivedAt),
		APKRef:           arguments.APKRef,
		AuthorizationRef: arguments.AuthorizationRef,
		AllowDomainsRef:  arguments.AllowDomainsRef,
		ProfileRef:       arguments.ProfileRef,
		OutputRef:        arguments.OutputRef,
		ReceivedAt:       receivedAt.UTC().Format(time.RFC3339Nano),
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return ScanRequest{}, err
	}
	if err := contracts.ValidateContract("DC-001", raw); err != nil {
		return ScanRequest{}, err
	}
	return request, nil
}

// WriteRejection writes one deterministic JSON line without a scan identity.
func WriteRejection(destination io.Writer, reason string) error {
	if destination == nil {
		return errors.New("rejection destination is required")
	}
	if !stableReason(reason) {
		return fmt.Errorf("invalid stable rejection reason %q", reason)
	}
	raw, err := json.Marshal(RejectionOutput{
		State:      "REQUEST_REJECTED",
		ReasonCode: reason,
		ExitCode:   RequestRejectedExit,
	})
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	_, err = destination.Write(raw)
	return err
}

func requestIdentity(arguments ScanArguments, receivedAt time.Time) string {
	semantic := strings.Join([]string{
		arguments.APKRef,
		arguments.AuthorizationRef,
		arguments.AllowDomainsRef,
		arguments.ProfileRef,
		arguments.OutputRef,
		receivedAt.UTC().Format(time.RFC3339Nano),
	}, "\x00")
	sum := sha256.Sum256([]byte(semantic))
	return "req:" + hex.EncodeToString(sum[:8])
}

func stableReason(reason string) bool {
	if reason == "" || strings.TrimSpace(reason) != reason {
		return false
	}
	for _, character := range reason {
		if (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') &&
			character != '_' {
			return false
		}
	}
	return true
}
