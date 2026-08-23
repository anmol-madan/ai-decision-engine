package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/enums"
	"github.com/google/uuid"
)

// Rule is a client-defined deterministic condition that produces an outcome.
type Rule struct {
	ID         string           `json:"id"`
	ClientID   string           `json:"client_id"`
	Name       string           `json:"name"`
	Version    int              `json:"version"`
	Format     enums.RuleFormat `json:"format"`
	Conditions json.RawMessage  `json:"conditions"`
	Outcome    string           `json:"outcome"`
	Priority   int              `json:"priority"`
	IsActive   bool             `json:"is_active"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
	CreatedBy  string           `json:"created_by,omitempty"`
}

// NewRule validates and returns a rule with version 1 and active state.
func NewRule(clientID, name string, format enums.RuleFormat, conditions json.RawMessage, outcome string, priority int) (*Rule, error) {
	if clientID == "" {
		return nil, fmt.Errorf("client_id cannot be empty")
	}
	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}
	if !format.IsValid() {
		return nil, fmt.Errorf("invalid format: %s", format)
	}
	if len(conditions) == 0 {
		return nil, fmt.Errorf("conditions cannot be empty")
	}
	if outcome == "" {
		return nil, fmt.Errorf("outcome cannot be empty")
	}

	now := time.Now().UTC()
	return &Rule{
		ID:         uuid.New().String(),
		ClientID:   clientID,
		Name:       name,
		Version:    1,
		Format:     format,
		Conditions: conditions,
		Outcome:    outcome,
		Priority:   priority,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (r *Rule) Validate() error {
	if r.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}
	if r.Name == "" {
		return fmt.Errorf("name is required")
	}
	if !r.Format.IsValid() {
		return fmt.Errorf("invalid format: %s", r.Format)
	}
	if len(r.Conditions) == 0 {
		return fmt.Errorf("conditions are required")
	}
	if r.Outcome == "" {
		return fmt.Errorf("outcome is required")
	}
	return nil
}

func (r *Rule) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}

func (r *Rule) String() string {
	return fmt.Sprintf("Rule{id: %s, client: %s, name: %s, v%d, outcome: %s}",
		r.ID, r.ClientID, r.Name, r.Version, r.Outcome)
}
