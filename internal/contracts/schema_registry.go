package contracts

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"apk-source-sink/schemas"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ContractViolation carries the stable consumer-visible failure code.
type ContractViolation struct {
	Code string
	Err  error
}

func (e *ContractViolation) Error() string {
	if e.Err == nil {
		return e.Code
	}
	return e.Code + ": " + e.Err.Error()
}

func (e *ContractViolation) Unwrap() error {
	return e.Err
}

type contractDefinition struct {
	File        string
	SchemaID    string
	Version     string
	FailureCode string
}

var contractDefinitions = map[string]contractDefinition{
	"DC-001": {"scan-request-v1.schema.json", "urn:apk-source-sink:scan-request:v1", "scan-request/v1", "INPUT_REQUEST_INVALID"},
	"DC-002": {"authorization-attestation-v1.schema.json", "urn:apk-source-sink:authorization-attestation:v1", "authorization-attestation/v1", "AUTH_REQUIRED"},
	"DC-003": {"allowed-domains-v1.schema.json", "urn:apk-source-sink:allowed-domains:v1", "allowed-domains/v1", "INPUT_ALLOWLIST_REQUIRED"},
	"DC-004": {"artifact-manifest-v1.schema.json", "urn:apk-source-sink:artifact-manifest:v1", "artifact-manifest/v1", "INPUT_APK_INVALID"},
	"DC-005": {"authorization-receipt-v1.schema.json", "urn:apk-source-sink:authorization-receipt:v1", "authorization-receipt/v1", "INTERNAL_AUTH_RECEIPT_INVALID"},
	"DC-006": {"scan-profile-v1.schema.json", "urn:apk-source-sink:scan-profile:v1", "scan-profile/v1", "ANALYZER_PROFILE_INVALID"},
	"DC-007": {"engine-capability-manifest-v1.schema.json", "urn:apk-source-sink:engine-capability-manifest:v1", "engine-capability-manifest/v1", "ANALYZER_PROFILE_INVALID"},
	"DC-008": {"worker-request-v1.schema.json", "urn:apk-source-sink:worker-request:v1", "worker-request/v1", "ENV_WORKER_REQUEST_INVALID"},
	"DC-009": {"analysis-result-v1.schema.json", "urn:apk-source-sink:analysis-result:v1", "analysis-result/v1", "ANALYZER_RESULT_INVALID"},
	"DC-010": {"taint-path-v1.schema.json", "urn:apk-source-sink:taint-path:v1", "taint-path/v1", "EVIDENCE_REF_INVALID"},
	"DC-011": {"dex-anchor-v1.schema.json", "urn:apk-source-sink:dex-anchor:v1", "dex-anchor/v1", "EVIDENCE_ANCHOR_UNRESOLVED"},
	"DC-012": {"network-binding-evidence-v1.schema.json", "urn:apk-source-sink:network-binding-evidence:v1", "network-binding-evidence/v1", "EVIDENCE_NETWORK_BINDING_INCOMPLETE"},
	"DC-013": {"finding-core-v1.schema.json", "urn:apk-source-sink:finding-core:v1", "finding-core/v1", "EVIDENCE_REF_INVALID"},
	"DC-014": {"explicit-empty-result-v1.schema.json", "urn:apk-source-sink:explicit-empty-result:v1", "explicit-empty-result/v1", "ANALYZER_RESULT_MISSING"},
	"DC-015": {"code-view-v1.schema.json", "urn:apk-source-sink:code-view:v1", "code-view/v1", "RENDER_READABLE_VIEW_FAILED"},
	"DC-016": {"report-v1.schema.json", "urn:apk-source-sink:report:v1", "report/v1", "INTERNAL_REPORT_INVALID"},
	"DC-017": {"scan-summary-v1.schema.json", "urn:apk-source-sink:scan-summary:v1", "scan-summary/v1", "INTERNAL_REPORT_INVALID"},
	"DC-018": {"bundle-manifest-v1.schema.json", "urn:apk-source-sink:bundle-manifest:v1", "bundle-manifest/v1", "INTERNAL_PUBLICATION_FAILED"},
	"DC-019": {"cli-event-v1.schema.json", "urn:apk-source-sink:cli-event:v1", "cli-event/v1", "INTERNAL_EVENT_INVALID"},
}

var compiledRegistry struct {
	once    sync.Once
	schemas map[string]*jsonschema.Schema
	err     error
}

// ValidateContract performs strict parsing and local Draft 2020-12 validation.
func ValidateContract(contractID string, raw []byte) error {
	definition, exists := contractDefinitions[contractID]
	if !exists {
		return violation("INTERNAL_CONTRACT_UNSUPPORTED", errors.New("unknown contract ID"))
	}
	value, err := ParseStrictJSON(raw)
	if err != nil {
		return violation(definition.FailureCode, err)
	}
	object, ok := value.(map[string]any)
	if !ok {
		return violation(definition.FailureCode, errors.New("contract root is not an object"))
	}
	version, _ := object["schema_version"].(string)
	if version != definition.Version {
		code := definition.FailureCode
		if contractID == "DC-005" || contractID > "DC-005" {
			code = "INTERNAL_CONTRACT_UNSUPPORTED"
		}
		return violation(code, fmt.Errorf("unsupported schema version %q", version))
	}

	registry, err := localSchemaRegistry()
	if err != nil {
		return violation("INTERNAL_SCHEMA_REGISTRY_INVALID", err)
	}
	if err := registry[contractID].Validate(value); err != nil {
		return violation(definition.FailureCode, err)
	}
	if err := validateCrossFieldSemantics(contractID, object); err != nil {
		return violation(definition.FailureCode, err)
	}
	return nil
}

// EvaluateAuthorization checks a structurally valid attestation against the inspected APK.
func EvaluateAuthorization(raw []byte, artifactSHA256 string) error {
	if err := ValidateContract("DC-002", raw); err != nil {
		return err
	}
	value, err := ParseStrictJSON(raw)
	if err != nil {
		return violation("AUTH_REQUIRED", err)
	}
	attested, _ := value.(map[string]any)["apk_sha256"].(string)
	if attested != artifactSHA256 {
		return violation("AUTH_ARTIFACT_MISMATCH", errors.New("attestation is bound to another APK"))
	}
	return nil
}

// ViolationCode extracts a stable contract failure code.
func ViolationCode(err error) string {
	var violation *ContractViolation
	if errors.As(err, &violation) {
		return violation.Code
	}
	return ""
}

func localSchemaRegistry() (map[string]*jsonschema.Schema, error) {
	compiledRegistry.once.Do(func() {
		compiler := jsonschema.NewCompiler()
		compiler.DefaultDraft(jsonschema.Draft2020)
		compiler.AssertFormat()
		compiler.UseLoader(localOnlySchemaLoader{})
		compiler.UseRegexpEngine(compileSchemaRegexp)

		for _, definition := range contractDefinitions {
			raw, err := schemas.Files.ReadFile("v1/" + definition.File)
			if err != nil {
				compiledRegistry.err = err
				return
			}
			document, err := ParseStrictJSON(raw)
			if err != nil {
				compiledRegistry.err = err
				return
			}
			if err := compiler.AddResource(definition.SchemaID, document); err != nil {
				compiledRegistry.err = err
				return
			}
		}

		compiledRegistry.schemas = make(map[string]*jsonschema.Schema, len(contractDefinitions))
		for contractID, definition := range contractDefinitions {
			schema, err := compiler.Compile(definition.SchemaID)
			if err != nil {
				compiledRegistry.err = err
				return
			}
			compiledRegistry.schemas[contractID] = schema
		}
	})
	return compiledRegistry.schemas, compiledRegistry.err
}

type localOnlySchemaLoader struct{}

func (localOnlySchemaLoader) Load(url string) (any, error) {
	return nil, fmt.Errorf("external schema loading forbidden: %s", url)
}

func validateCrossFieldSemantics(contractID string, value map[string]any) error {
	if contractID != "DC-019" {
		return nil
	}
	if value["state"] == "REQUEST_REJECTED" && value["scan_id"] != nil {
		return errors.New("request rejection cannot carry a scan ID")
	}
	return nil
}

func violation(code string, err error) *ContractViolation {
	return &ContractViolation{Code: code, Err: err}
}

type localSchemaRegexp struct {
	pattern string
	match   func(string) bool
}

func (expression *localSchemaRegexp) String() string {
	return expression.pattern
}

func (expression *localSchemaRegexp) MatchString(value string) bool {
	return expression.match(value)
}

func compileSchemaRegexp(pattern string) (jsonschema.Regexp, error) {
	const acceptedPathPattern = `^(?!/)(?!.*(?:^|/)\.\.?(?:/|$))(?!.*\\)[^\u0000]+$`
	const acceptedDomainPattern = `^(?=.{1,253}$)(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)(?:\.(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?))*$`

	switch pattern {
	case acceptedPathPattern:
		return &localSchemaRegexp{
			pattern: pattern,
			match: func(value string) bool {
				if value == "" || strings.HasPrefix(value, "/") ||
					strings.Contains(value, `\`) || strings.ContainsRune(value, 0) {
					return false
				}
				for _, segment := range strings.Split(value, "/") {
					if segment == "" || segment == "." || segment == ".." {
						return false
					}
				}
				return true
			},
		}, nil
	case acceptedDomainPattern:
		compiled, err := regexp.Compile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)(?:\.(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?))*$`)
		if err != nil {
			return nil, err
		}
		return &localSchemaRegexp{
			pattern: pattern,
			match: func(value string) bool {
				return len(value) >= 1 && len(value) <= 253 && compiled.MatchString(value)
			},
		}, nil
	}
	if strings.Contains(pattern, "(?") {
		return nil, fmt.Errorf("unsupported lookaround pattern %q", pattern)
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &localSchemaRegexp{pattern: pattern, match: compiled.MatchString}, nil
}
