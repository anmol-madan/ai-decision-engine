package enums

// ActionType defines how a decision outcome is executed.
type ActionType string

const (
	Webhook ActionType = "WEBHOOK"
	DBWrite ActionType = "DB_WRITE"
)

// String implements fmt.Stringer.
func (at ActionType) String() string {
	return string(at)
}

// IsValid reports whether at is a known action type.
func (at ActionType) IsValid() bool {
	switch at {
	case Webhook, DBWrite:
		return true
	}
	return false
}
