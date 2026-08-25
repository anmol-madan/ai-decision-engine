package interfaces

import (
	"context"

	"github.com/anmol-madan/ai-decision-engine/internal/core/domain/models"
)

type AuditLogger interface {
	LogDecision(ctx context.Context, decision *models.Decision) error
	LogAction(ctx context.Context, action *models.ActionLog) error
}
