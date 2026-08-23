package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/enums"
	"github.com/google/uuid"
)

// ActionEvent is a concrete action ready for execution by a worker.
type ActionEvent struct {
	ID         string                 `json:"id"`
	DecisionID string                 `json:"decision_id"`
	ActionType enums.ActionType       `json:"action_type"`
	Payload    map[string]interface{} `json:"payload"`
	Priority   int                    `json:"priority"`
	MaxRetries int                    `json:"max_retries"`
	CreatedAt  time.Time              `json:"created_at"`
}

// NewActionEvent validates and returns an action event with a generated ID.
func NewActionEvent(decisionID string, actionType enums.ActionType, payload map[string]interface{}, priority, maxRetries int) (*ActionEvent, error) {
	if decisionID == "" {
		return nil, fmt.Errorf("decision_id cannot be empty")
	}
	if !actionType.IsValid() {
		return nil, fmt.Errorf("invalid action type: %s", actionType)
	}
	if payload == nil {
		payload = make(map[string]interface{})
	}

	return &ActionEvent{
		ID:         uuid.New().String(),
		DecisionID: decisionID,
		ActionType: actionType,
		Payload:    payload,
		Priority:   priority,
		MaxRetries: maxRetries,
		CreatedAt:  time.Now().UTC(),
	}, nil
}

func (ae *ActionEvent) ToJSON() ([]byte, error) {
	return json.Marshal(ae)
}

func (ae *ActionEvent) String() string {
	return fmt.Sprintf("ActionEvent{id: %s, decision: %s, type: %s}",
		ae.ID, ae.DecisionID, ae.ActionType)
}

// ActionMapping defines how a decision outcome maps to an action.
type ActionMapping struct {
	ID         string                 `json:"id"`
	ClientID   string                 `json:"client_id"`
	Outcome    string                 `json:"outcome"`
	ActionType enums.ActionType       `json:"action_type"`
	Config     map[string]interface{} `json:"config"`
	Priority   int                    `json:"priority"`
	MaxRetries int                    `json:"max_retries"`
}

// ActionLog records the execution history of an action.
type ActionLog struct {
	ID           string                 `json:"id"`
	DecisionID   string                 `json:"decision_id"`
	ActionType   enums.ActionType       `json:"action_type"`
	Payload      map[string]interface{} `json:"payload"`
	Status       string                 `json:"status"`
	AttemptCount int                    `json:"attempt_count"`
	LastError    string                 `json:"last_error,omitempty"`
	ExecutedAt   *time.Time             `json:"executed_at,omitempty"`
	CompletedAt  *time.Time             `json:"completed_at,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}
