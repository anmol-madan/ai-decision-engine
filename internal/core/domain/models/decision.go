package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/enums"
	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/value_objects"
	"github.com/google/uuid"
)

// Decision is the outcome of evaluating an event.
type Decision struct {
	ID         string                         `json:"id"`
	EventID    string                         `json:"event_id"`
	ClientID   string                         `json:"client_id"`
	Outcome    string                         `json:"outcome"`
	Confidence *value_objects.ConfidenceScore `json:"confidence"`
	Source     enums.DecisionSource           `json:"source"`
	Metadata   map[string]interface{}         `json:"metadata,omitempty"`
	LatencyMs  int64                          `json:"latency_ms"`
	CreatedAt  time.Time                      `json:"created_at"`
}

// NewDecision creates a decision with a generated ID and timestamp.
func NewDecision(eventID, clientID, outcome string, confidence *value_objects.ConfidenceScore, source enums.DecisionSource) *Decision {
	return &Decision{
		ID:         uuid.New().String(),
		EventID:    eventID,
		ClientID:   clientID,
		Outcome:    outcome,
		Confidence: confidence,
		Source:     source,
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now().UTC(),
	}
}

// DefaultDecision is the fallback when no rule or AI produces a result.
func DefaultDecision(event *Event) *Decision {
	return &Decision{
		ID:         uuid.New().String(),
		EventID:    event.ID,
		ClientID:   event.ClientID,
		Outcome:    "DEFAULT_ACTION",
		Confidence: value_objects.MustNewConfidenceScore(0.0, enums.Deterministic),
		Source:     enums.DefaultSource,
		Metadata:   map[string]interface{}{"reason": "no_match"},
		CreatedAt:  time.Now().UTC(),
	}
}

// IsConfident reports whether the decision meets the threshold for skipping AI fallback.
func (d *Decision) IsConfident() bool {
	if d.Confidence == nil {
		return false
	}
	return d.Confidence.IsHighConfidence()
}

func (d *Decision) ToJSON() ([]byte, error) {
	return json.Marshal(d)
}

func (d *Decision) String() string {
	return fmt.Sprintf("Decision{id: %s, event: %s, outcome: %s, source: %s}",
		d.ID, d.EventID, d.Outcome, d.Source)
}
