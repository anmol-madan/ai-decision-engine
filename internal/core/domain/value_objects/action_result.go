package value_objects

import (
	"fmt"
	"time"
)

// ActionResult captures the outcome of executing an action.
type ActionResult struct {
	Success    bool      `json:"success"`
	Error      string    `json:"error,omitempty"`
	LatencyMs  int64     `json:"latency_ms"`
	ExecutedAt time.Time `json:"executed_at"`
}

// NewSuccessResult returns a successful action result.
func NewSuccessResult(latencyMs int64) *ActionResult {
	return &ActionResult{
		Success:    true,
		LatencyMs:  latencyMs,
		ExecutedAt: time.Now().UTC(),
	}
}

// NewFailureResult returns a failed action result.
func NewFailureResult(err error, latencyMs int64) *ActionResult {
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	return &ActionResult{
		Success:    false,
		Error:      errStr,
		LatencyMs:  latencyMs,
		ExecutedAt: time.Now().UTC(),
	}
}

// String implements fmt.Stringer.
func (ar *ActionResult) String() string {
	status := "SUCCESS"
	if !ar.Success {
		status = "FAILURE"
	}
	return fmt.Sprintf("ActionResult{status: %s, latency: %dms}", status, ar.LatencyMs)
}
