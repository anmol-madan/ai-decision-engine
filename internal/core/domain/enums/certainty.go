package enums

// Certainty indicates whether a decision was deterministic or probabilistic.
type Certainty string

const (
	Deterministic Certainty = "DETERMINISTIC"
	Probabilistic Certainty = "PROBABILISTIC"
)

// String implements fmt.Stringer.
func (c Certainty) String() string {
	return string(c)
}

// IsValid reports whether c is a known certainty value.
func (c Certainty) IsValid() bool {
	switch c {
	case Deterministic, Probabilistic:
		return true
	}
	return false
}
