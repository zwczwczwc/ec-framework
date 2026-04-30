package node

type CapabilityProfile struct {
	CapabilityID         string            `json:"capability_id"`
	CapabilityKind       string            `json:"capability_kind"`
	InputContractSummary string            `json:"input_contract_summary"`
	OutputContractSummary string           `json:"output_contract_summary"`
	Constraints          map[string]string `json:"constraints,omitempty"`
	ProtocolSupport      []string          `json:"protocol_support,omitempty"`
}
