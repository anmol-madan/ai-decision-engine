package models

// ModelResponse is the raw output from an AI provider.
type ModelResponse struct {
	Outcome    string  `json:"outcome"`
	Confidence float64 `json:"confidence"`
	Reasoning  string  `json:"reasoning,omitempty"`
	LatencyMs  int64   `json:"latency_ms"`
}

// ParsedResponse is the structured result after validation.
type ParsedResponse struct {
	Outcome    string  `json:"outcome"`
	Confidence float64 `json:"confidence"`
}
