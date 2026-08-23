package enums

// RuleFormat identifies the syntax used to express rule conditions.
type RuleFormat string

const (
	JSONLogic RuleFormat = "jsonlogic"
)

// String implements fmt.Stringer.
func (rf RuleFormat) String() string {
	return string(rf)
}

// IsValid reports whether rf is a known rule format.
func (rf RuleFormat) IsValid() bool {
	switch rf {
	case JSONLogic:
		return true
	}
	return false
}
