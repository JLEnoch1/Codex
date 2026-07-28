package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"apk-source-sink/internal/contracts"
)

func TestScanArguments(t *testing.T) {
	valid := []string{
		"scan",
		"inputs/app.apk",
		"inputs/authorization.json",
		"inputs/allowed-domains.json",
		"profiles/scan-profile.json",
		"outputs/scan-001",
	}
	arguments, err := ParseScanArguments(valid)
	if err != nil {
		t.Fatal(err)
	}
	if arguments.APKRef != valid[1] || arguments.OutputRef != valid[5] {
		t.Fatal("five scan references were reordered")
	}

	receivedAt := time.Date(2026, 7, 27, 0, 0, 0, 123, time.UTC)
	request, err := NewScanRequest(arguments, receivedAt)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := contracts.ValidateContract("DC-001", raw); err != nil {
		t.Fatalf("scan request producer violated DC-001: %v", err)
	}
	replayed, err := NewScanRequest(arguments, receivedAt)
	if err != nil || replayed != request {
		t.Fatal("identical command facts did not produce an identical request")
	}

	invalid := [][]string{
		nil,
		{"scan"},
		append(valid, "extra"),
		append([]string{"other"}, valid[1:]...),
		{"scan", "", valid[2], valid[3], valid[4], valid[5]},
		{"scan", valid[1], valid[1], valid[3], valid[4], valid[5]},
		{"scan", "/absolute.apk", valid[2], valid[3], valid[4], valid[5]},
		{"scan", "../outside.apk", valid[2], valid[3], valid[4], valid[5]},
	}
	for index, candidate := range invalid {
		parsed, parseErr := ParseScanArguments(candidate)
		if parseErr == nil {
			_, parseErr = NewScanRequest(parsed, receivedAt)
		}
		if parseErr == nil {
			t.Fatalf("invalid command %d was accepted", index)
		}
	}

	var first bytes.Buffer
	var second bytes.Buffer
	if err := WriteRejection(&first, InvalidRequestReason); err != nil {
		t.Fatal(err)
	}
	if err := WriteRejection(&second, InvalidRequestReason); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() ||
		!strings.Contains(first.String(), `"state":"REQUEST_REJECTED"`) ||
		strings.Contains(first.String(), "scan_id") {
		t.Fatal("rejection output is unstable or carries a scan identity")
	}
}
