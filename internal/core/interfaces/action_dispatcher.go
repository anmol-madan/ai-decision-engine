package interfaces

import (
	"context"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/models"
)

type ActionDispatcher interface {
	Dispatch(ctx context.Context, decision *models.Decision, mapping *models.ActionMapping) (*models.ActionEvent, error)
}
