package enums

// DecisionSource identifies which engine produced a decision.
type DecisionSource string

const (
	RuleEngine    DecisionSource = "RULE_ENGINE"
	AIEngine      DecisionSource = "AI_ENGINE"
	AIFallback    DecisionSource = "AI_FALLBACK"
	DefaultSource DecisionSource = "DEFAULT"
)

// String implements fmt.Stringer.
func (ds DecisionSource) String() string {
	return string(ds)
}

// IsValid reports whether ds is a known decision source.
func (ds DecisionSource) IsValid() bool {
	switch ds {
	case RuleEngine, AIEngine, AIFallback, DefaultSource:
		return true
	}
	return false
}
