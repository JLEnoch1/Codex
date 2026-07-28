package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"apk-source-sink/internal/contracts"
)

type evidenceDecisionCase struct {
	Name         string `json:"name"`
	Contract     string `json:"contract"`
	Fixture      string `json:"fixture"`
	Mutation     string `json:"mutation"`
	WantValid    bool   `json:"want_valid"`
	ExpectedCode string `json:"expected_code"`
}

func TestCT010014EvidenceDecisionContracts(t *testing.T) {
	root := repositoryRoot(t)
	fixtureRoot := filepath.Join(root, "testdata/contracts/DC-010-014")
	var cases []evidenceDecisionCase
	readFixtureJSON(t, filepath.Join(fixtureRoot, "cases.json"), &cases)

	required := map[string]bool{
		"partial-path":         false,
		"display-only-anchor":  false,
		"incomplete-binding":   false,
		"renderer-producer":    false,
		"unsupported-as-empty": false,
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
			raw = mutateEvidenceDecisionFixture(t, raw, item.Mutation)
			err = contracts.ValidateContract(item.Contract, raw)
			if item.WantValid {
				if err != nil {
					expectedContractFailure(t, "valid evidence/decision producer fixture was rejected")
				}
			} else if contracts.ViolationCode(err) != item.ExpectedCode {
				expectedContractFailure(t, "invalid evidence/decision fixture returned the wrong failure code")
			}
		})
	}
	for oracle, present := range required {
		if !present {
			t.Fatalf("fixture setup failed: missing %s oracle", oracle)
		}
	}
	t.Run("CT-010 cross-artifact anchors", func(t *testing.T) {
		path := readFixtureBytes(t, filepath.Join(fixtureRoot, "taint-path.valid.json"))
		source := readFixtureBytes(t, filepath.Join(fixtureRoot, "dex-anchor.valid.json"))
		crossArtifact := readFixtureBytes(t, filepath.Join(fixtureRoot, "dex-anchor.cross-artifact.json"))
		err := contracts.ValidateEvidenceSet(path, source, crossArtifact)
		if contracts.ViolationCode(err) != "EVIDENCE_REF_INVALID" {
			expectedContractFailure(t, "cross-artifact path and anchor set was accepted")
		}
	})
}

func mutateEvidenceDecisionFixture(t *testing.T, raw []byte, mutation string) []byte {
	t.Helper()
	if mutation == "" {
		return raw
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	switch mutation {
	case "partial-path":
		value["complete"] = false
	case "display-only-anchor":
		delete(value, "file_offset")
		delete(value, "code_unit_offset")
	case "incomplete-binding":
		delete(value, "stream_anchor_id")
	case "renderer-producer":
		value["producer"].(map[string]any)["name"] = "readable-view-renderer"
	case "unsupported-as-empty":
		value["finding_count"] = nil
		value["outcome"] = "UNSUPPORTED"
	default:
		t.Fatalf("fixture setup failed: unknown mutation %q", mutation)
	}
	mutated, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	return mutated
}

func readFixtureBytes(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	return raw
}
