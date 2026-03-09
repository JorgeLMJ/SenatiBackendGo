package ports

import (
	"context"
	"examSenati/internal/core/domain"
)

// LogRepository define la regla para guardar la actividad en la BD
type LogRepository interface {
	Save(ctx context.Context, log *domain.ActivityLog) error
}

// LogService define el caso de uso
type LogService interface {
	SaveActivity(ctx context.Context, log *domain.ActivityLog) error
}
