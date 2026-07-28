package contract_test

import "testing"

func TestCT001019AllContracts(t *testing.T) {
	t.Run("DC-001-005", TestCT001005InputIdentityContracts)
	t.Run("DC-006-009", TestCT006009ProfileWorkerContracts)
	t.Run("DC-010-014", TestCT010014EvidenceDecisionContracts)
	t.Run("DC-015-019", TestCT015019ViewOutputContracts)
}
