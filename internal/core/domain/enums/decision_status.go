package enums

// DecisionStatus tracks where a decision is in its lifecycle.
type DecisionStatus string

const (
	Pending    DecisionStatus = "PENDING"
	Processing DecisionStatus = "PROCESSING"
	Completed  DecisionStatus = "COMPLETED"
	Failed     DecisionStatus = "FAILED"
)

// String implements fmt.Stringer.
func (ds DecisionStatus) String() string {
	return string(ds)
}

// IsValid reports whether ds is a known decision status.
func (ds DecisionStatus) IsValid() bool {
	switch ds {
	case Pending, Processing, Completed, Failed:
		return true
	}
	return false
}
