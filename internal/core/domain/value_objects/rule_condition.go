package value_objects

import "fmt"

// RuleCondition is a single predicate within a rule.
type RuleCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

// Validate returns nil if the condition is well-formed.
func (rc *RuleCondition) Validate() error {
	if rc.Field == "" {
		return fmt.Errorf("field cannot be empty")
	}
	if rc.Operator == "" {
		return fmt.Errorf("operator cannot be empty")
	}
	return nil
}

// String implements fmt.Stringer.
func (rc *RuleCondition) String() string {
	return fmt.Sprintf("%s %s %v", rc.Field, rc.Operator, rc.Value)
}
