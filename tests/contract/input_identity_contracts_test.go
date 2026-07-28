package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"apk-source-sink/internal/contracts"
)

type inputContractCase struct {
	Name         string `json:"name"`
	Contract     string `json:"contract"`
	Fixture      string `json:"fixture"`
	Mutation     string `json:"mutation"`
	WantValid    bool   `json:"want_valid"`
	ExpectedCode string `json:"expected_code"`
}

func TestCT001005InputIdentityContracts(t *testing.T) {
	root := repositoryRoot(t)
	fixtureRoot := filepath.Join(root, "testdata/contracts/DC-001-005")
	var cases []inputContractCase
	readFixtureJSON(t, filepath.Join(fixtureRoot, "cases.json"), &cases)

	seen := make(map[string]map[string]bool)
	for _, item := range cases {
		item := item
		if seen[item.Contract] == nil {
			seen[item.Contract] = make(map[string]bool)
		}
		seen[item.Contract][item.Mutation] = true
		t.Run(item.Name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(fixtureRoot, item.Fixture))
			if err != nil {
				t.Fatalf("fixture setup failed: %v", err)
			}
			raw = mutateFixture(t, raw, item.Mutation)
			err = contracts.ValidateContract(item.Contract, raw)
			if item.WantValid {
				if err != nil {
					expectedContractFailure(t, "valid producer fixture was rejected: "+err.Error())
				}
			} else if contracts.ViolationCode(err) != item.ExpectedCode {
				expectedContractFailure(t, "consumer returned the wrong stable failure code")
			}
		})
	}

	for _, contractID := range []string{"DC-001", "DC-002", "DC-003", "DC-004", "DC-005"} {
		for _, oracle := range []string{"", "missing-required", "unknown-major", "bound"} {
			if !seen[contractID][oracle] {
				t.Fatalf("fixture setup failed: %s lacks %q oracle", contractID, oracle)
			}
		}
	}
	t.Run("CT-002 valid but out of scope", testCT002ValidButOutOfScopeAuthorization)
}

func testCT002ValidButOutOfScopeAuthorization(t *testing.T) {
	root := repositoryRoot(t)
	raw, err := os.ReadFile(filepath.Join(
		root,
		"testdata/contracts/DC-001-005/authorization.valid-out-of-scope.json",
	))
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	if err := contracts.ValidateContract("DC-002", raw); err != nil {
		expectedContractFailure(t, "out-of-scope oracle must remain structurally valid")
	}
	const submittedAPK = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if code := contracts.ViolationCode(contracts.EvaluateAuthorization(raw, submittedAPK)); code != "AUTH_ARTIFACT_MISMATCH" {
		expectedContractFailure(t, "structurally valid out-of-scope authorization was not rejected")
	}
}

func mutateFixture(t *testing.T, raw []byte, mutation string) []byte {
	t.Helper()
	if mutation == "" {
		return raw
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	switch mutation {
	case "missing-required":
		delete(value, requiredFieldFor(value["schema_version"]))
	case "unknown-major":
		value["schema_version"] = "unknown-contract/v2"
	case "bound":
		applyBoundViolation(value)
	default:
		t.Fatalf("fixture setup failed: unknown mutation %q", mutation)
	}
	mutated, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	return mutated
}

func requiredFieldFor(version any) string {
	switch version {
	case "scan-request/v1":
		return "allow_domains_ref"
	case "authorization-attestation/v1":
		return "authority_reference"
	case "allowed-domains/v1":
		return "source_sha256"
	case "artifact-manifest/v1":
		return "signer_sha256"
	default:
		return "authority_reference"
	}
}

func applyBoundViolation(value map[string]any) {
	switch value["schema_version"] {
	case "scan-request/v1":
		value["output_ref"] = "/" + string(make([]byte, 1025))
	case "authorization-attestation/v1":
		value["subject"] = string(make([]byte, 257))
	case "allowed-domains/v1":
		domains := make([]any, 1025)
		for index := range domains {
			domains[index] = "d" + decimal(index) + ".example"
		}
		value["domains"] = domains
	case "artifact-manifest/v1":
		value["size_bytes"] = float64(1073741825)
	case "authorization-receipt/v1":
		value["authority_reference"] = string(make([]byte, 513))
	}
}

func decimal(value int) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	position := len(digits)
	for value > 0 {
		position--
		digits[position] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[position:])
}

func readFixtureJSON(t *testing.T, path string, target any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repository root not found")
		}
		dir = parent
	}
}

func expectedContractFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "CT-001-005"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, message)
}
