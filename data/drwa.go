package data

// DRWAEventMaterialization contains DRWA-specific event extraction metadata.
type DRWAEventMaterialization struct {
	TxHash        string   `json:"txHash"`
	Identifier    string   `json:"identifier"`
	TokenID       string   `json:"tokenId,omitempty"`
	Holder        string   `json:"holder,omitempty"`
	PolicyVersion uint64   `json:"policyVersion,omitempty"`
	DenialCode    string   `json:"denialCode,omitempty"`
	Topics        []string `json:"topics,omitempty"`
	Timestamp     uint64   `json:"timestamp,omitempty"`
	TimestampMs   uint64   `json:"timestampMs,omitempty"`
}
