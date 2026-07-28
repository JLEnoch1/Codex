package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"apk-source-sink/internal/contracts"
)

type viewOutputCase struct {
	Name         string `json:"name"`
	Contract     string `json:"contract"`
	Fixture      string `json:"fixture"`
	Mutation     string `json:"mutation"`
	WantValid    bool   `json:"want_valid"`
	ExpectedCode string `json:"expected_code"`
}

func TestCT015019ViewOutputContracts(t *testing.T) {
	root := repositoryRoot(t)
	fixtureRoot := filepath.Join(root, "testdata/contracts/DC-015-019")
	var cases []viewOutputCase
	readFixtureJSON(t, filepath.Join(fixtureRoot, "cases.json"), &cases)

	required := map[string]bool{
		"authoritative-view":     false,
		"broken-report-ref":      false,
		"unsupported-count-zero": false,
		"incomplete-count-zero":  false,
		"unsafe-bundle-path":     false,
		"rejection-with-scan-id": false,
	}
	for _, item := range cases {
		item := item
		if _, ok := required[item.Mutation]; ok {
			required[item.Mutation] = true
		}
		t.Run(item.Name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(fixtureRoot, item.Fixture))
			if err != nil {
				t.Fatalf("fixture setup failed: %v", err)
			}
			raw = mutateViewOutputFixture(t, raw, item.Mutation)
			err = contracts.ValidateContract(item.Contract, raw)
			if item.WantValid {
				if err != nil {
					expectedContractFailure(t, "valid view/output producer fixture was rejected")
				}
			} else if contracts.ViolationCode(err) != item.ExpectedCode {
				expectedContractFailure(t, "invalid view/output fixture returned the wrong failure code")
			}
		})
	}
	for oracle, present := range required {
		if !present {
			t.Fatalf("fixture setup failed: missing %s oracle", oracle)
		}
	}
}

func mutateViewOutputFixture(t *testing.T, raw []byte, mutation string) []byte {
	t.Helper()
	if mutation == "" {
		return raw
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	switch mutation {
	case "authoritative-view":
		value["authoritative"] = true
	case "broken-report-ref":
		value["evidence_refs"] = []any{"../other-scan/evidence.json"}
	case "unsupported-count-zero":
		value["terminal_state"] = "UNSUPPORTED"
		value["finding_count"] = float64(0)
		value["failure_class"] = "NONE"
		value["reason_code"] = "SUPPORT_DYNAMIC_LOADING"
		value["exit_code"] = float64(3)
	case "incomplete-count-zero":
		value["terminal_state"] = "INCOMPLETE"
		value["finding_count"] = float64(0)
		value["failure_class"] = "ANALYSIS"
		value["reason_code"] = "ANALYSIS_FAILED"
		value["exit_code"] = float64(4)
	case "unsafe-bundle-path":
		value["files"].([]any)[0].(map[string]any)["path"] = "../escape.json"
	case "rejection-with-scan-id":
		value["event"] = "request_rejected"
		value["scan_id"] = "scan:12345678"
		value["state"] = "REQUEST_REJECTED"
		value["reason_code"] = "AUTH_REQUIRED"
	default:
		t.Fatalf("fixture setup failed: unknown mutation %q", mutation)
	}
	mutated, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	return mutated
}
