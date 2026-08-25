package interfaces

import (
	"context"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/models"
)

// T is always a pointer type (*models.Rule, *models.AIConfig, etc.).
type Repository[T any] interface {
	GetByID(ctx context.Context, id string) (T, error)
	Create(ctx context.Context, entity T) (T, error)
	Update(ctx context.Context, entity T) (T, error)
	Delete(ctx context.Context, id string) error
}

type RuleRepository interface {
	Repository[*models.Rule]
	GetActiveByClient(ctx context.Context, clientID string) ([]*models.Rule, error)
	GetVersionHistory(ctx context.Context, ruleID string) ([]*models.Rule, error)
}

type AIConfigRepository interface {
	Repository[*models.AIConfig]
	GetByClient(ctx context.Context, clientID string) (*models.AIConfig, error)
}
