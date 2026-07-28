package contracts

import (
	"errors"
	"fmt"
)

// ValidateEvidenceSet resolves a path and its anchors without permitting cross-artifact
// references. The implementation is supplied after the local schema registry is available.
func ValidateEvidenceSet(pathRaw []byte, anchorDocuments ...[]byte) error {
	if err := ValidateContract("DC-010", pathRaw); err != nil {
		return err
	}
	pathValue, err := ParseStrictJSON(pathRaw)
	if err != nil {
		return violation("EVIDENCE_REF_INVALID", err)
	}
	path := pathValue.(map[string]any)
	artifact, _ := path["artifact_sha256"].(string)
	required := map[string]bool{
		path["source_anchor_id"].(string): false,
		path["sink_anchor_id"].(string):   false,
	}
	for _, nodeValue := range path["nodes"].([]any) {
		required[nodeValue.(map[string]any)["anchor_id"].(string)] = false
	}

	for _, anchorRaw := range anchorDocuments {
		if err := ValidateContract("DC-011", anchorRaw); err != nil {
			return violation("EVIDENCE_REF_INVALID", err)
		}
		anchorValue, err := ParseStrictJSON(anchorRaw)
		if err != nil {
			return violation("EVIDENCE_REF_INVALID", err)
		}
		anchor := anchorValue.(map[string]any)
		if anchor["artifact_sha256"] != artifact {
			return violation("EVIDENCE_REF_INVALID", errors.New("anchor crosses artifact identity"))
		}
		if anchorID, ok := anchor["anchor_id"].(string); ok {
			if _, expected := required[anchorID]; expected {
				required[anchorID] = true
			}
		}
	}
	for anchorID, resolved := range required {
		if !resolved {
			return violation("EVIDENCE_REF_INVALID", fmt.Errorf("anchor %s is unresolved", anchorID))
		}
	}
	return nil
}
