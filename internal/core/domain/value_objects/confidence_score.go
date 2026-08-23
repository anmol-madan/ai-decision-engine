package value_objects

import (
	"fmt"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/enums"
)

// ConfidenceScore is an immutable value object representing decision confidence.
// Score must be in [0.0, 1.0].
type ConfidenceScore struct {
	Score     float64         `json:"score"`
	Certainty enums.Certainty `json:"certainty"`
}

// NewConfidenceScore validates and returns a ConfidenceScore.
// Returns error if score outside [0.0, 1.0] or certainty is invalid.
func NewConfidenceScore(score float64, certainty enums.Certainty) (*ConfidenceScore, error) {
	if score < 0.0 || score > 1.0 {
		return nil, fmt.Errorf("score %f out of range [0.0, 1.0]", score)
	}
	if !certainty.IsValid() {
		return nil, fmt.Errorf("invalid certainty: %s", certainty)
	}
	return &ConfidenceScore{
		Score:     score,
		Certainty: certainty,
	}, nil
}

// MustNewConfidenceScore panics if score or certainty is invalid.
// Use only when inputs are hardcoded or already validated.
func MustNewConfidenceScore(score float64, certainty enums.Certainty) *ConfidenceScore {
	cs, err := NewConfidenceScore(score, certainty)
	if err != nil {
		panic(err)
	}
	return cs
}

// IsHighConfidence reports whether the score meets the threshold for skipping AI fallback.
func (cs *ConfidenceScore) IsHighConfidence() bool {
	return cs.Score >= 0.8
}

// String implements fmt.Stringer.
func (cs *ConfidenceScore) String() string {
	return fmt.Sprintf("ConfidenceScore{score: %.3f, certainty: %s}", cs.Score, cs.Certainty)
}

// Equals reports whether cs and other have identical Score and Certainty.
func (cs *ConfidenceScore) Equals(other *ConfidenceScore) bool {
	if other == nil {
		return false
	}
	return cs.Score == other.Score && cs.Certainty == other.Certainty
}
