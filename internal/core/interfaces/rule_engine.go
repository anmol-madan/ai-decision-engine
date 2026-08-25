package interfaces

import (
	"context"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/models"
)

type RuleEngine interface {
	Evaluate(ctx context.Context, event *models.Event, ruleSet *models.RuleSet) (*models.Decision, error)
	Supports(ruleSet *models.RuleSet) bool
}
