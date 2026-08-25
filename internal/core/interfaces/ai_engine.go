package interfaces

import (
	"context"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/models"
)

type AIEngine interface {
	Evaluate(ctx context.Context, event *models.Event, config *models.AIConfig) (*models.Decision, error)
	HealthCheck(ctx context.Context) bool
}
