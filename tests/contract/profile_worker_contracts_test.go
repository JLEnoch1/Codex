package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"apk-source-sink/internal/contracts"
)

type profileWorkerCase struct {
	Name         string `json:"name"`
	Contract     string `json:"contract"`
	Fixture      string `json:"fixture"`
	Mutation     string `json:"mutation"`
	WantValid    bool   `json:"want_valid"`
	ExpectedCode string `json:"expected_code"`
}

func TestCT006009ProfileWorkerContracts(t *testing.T) {
	root := repositoryRoot(t)
	fixtureRoot := filepath.Join(root, "testdata/contracts/DC-006-009")
	var cases []profileWorkerCase
	readFixtureJSON(t, filepath.Join(fixtureRoot, "cases.json"), &cases)

	requiredOracles := map[string]bool{
		"profile-missing-identity":   false,
		"capability-unknown-schema":  false,
		"worker-expanded-privileges": false,
		"empty-without-proof":        false,
		"empty-with-fatal":           false,
	}
	for _, item := range cases {
		item := item
		if _, ok := requiredOracles[item.Mutation]; ok {
			requiredOracles[item.Mutation] = true
		}
		t.Run(item.Name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(fixtureRoot, item.Fixture))
			if err != nil {
				t.Fatalf("fixture setup failed: %v", err)
			}
			raw = mutateProfileWorkerFixture(t, raw, item.Mutation)
			err = contracts.ValidateContract(item.Contract, raw)
			if item.WantValid {
				if err != nil {
					expectedContractFailure(t, "valid profile/worker producer fixture was rejected")
				}
			} else if contracts.ViolationCode(err) != item.ExpectedCode {
				expectedContractFailure(t, "invalid profile/worker fixture returned the wrong failure code")
			}
		})
	}
	for oracle, present := range requiredOracles {
		if !present {
			t.Fatalf("fixture setup failed: missing %s oracle", oracle)
		}
	}
}

func mutateProfileWorkerFixture(t *testing.T, raw []byte, mutation string) []byte {
	t.Helper()
	if mutation == "" {
		return raw
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	switch mutation {
	case "profile-missing-identity":
		delete(value, "rule_sha256")
	case "capability-unknown-schema":
		value["output_schemas"] = []any{"analysis-result/v2"}
	case "worker-expanded-privileges":
		value["network"] = "HOST"
		mounts := value["input_mounts"].([]any)
		mounts[0].(map[string]any)["mode"] = "READ_WRITE"
	case "empty-without-proof":
		value["completion_proof"] = nil
	case "empty-with-fatal":
		value["fatal_status"] = "MATCHED"
	default:
		t.Fatalf("fixture setup failed: unknown mutation %q", mutation)
	}
	mutated, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	return mutated
}
