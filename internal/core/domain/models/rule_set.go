package models

import (
	"fmt"
	"sort"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/enums"
)

// RuleSet holds all active rules for a single client evaluation.
// The RuleEngine evaluates an event against every rule in priority order.
type RuleSet struct {
	ClientID string           `json:"client_id"`
	Format   enums.RuleFormat `json:"format"`
	Rules    []*Rule          `json:"rules"`
}

// NewRuleSet compiles a slice of rules into an evaluable set.
// Validates all rules share the same format and sorts by priority (highest first).
func NewRuleSet(rules []*Rule) (*RuleSet, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("cannot create rule set from empty rules")
	}

	format := rules[0].Format
	for i, rule := range rules {
		if rule.Format != format {
			return nil, fmt.Errorf("rule at index %d has format %s, expected %s", i, rule.Format, format)
		}
	}

	// Sort by priority descending — highest priority evaluated first
	sorted := make([]*Rule, len(rules))
	copy(sorted, rules)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority > sorted[j].Priority
	})

	return &RuleSet{
		ClientID: rules[0].ClientID,
		Format:   format,
		Rules:    sorted,
	}, nil
}

func (rs *RuleSet) Validate() error {
	if rs.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}
	if !rs.Format.IsValid() {
		return fmt.Errorf("invalid format: %s", rs.Format)
	}
	if len(rs.Rules) == 0 {
		return fmt.Errorf("rules cannot be empty")
	}
	return nil
}

func (rs *RuleSet) String() string {
	return fmt.Sprintf("RuleSet{client: %s, format: %s, rules: %d}",
		rs.ClientID, rs.Format, len(rs.Rules))
}
