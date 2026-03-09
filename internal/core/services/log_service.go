package services

import (
	"context"
	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"
)

type logService struct {
	logRepo ports.LogRepository
}

func NewLogService(logRepo ports.LogRepository) ports.LogService {
	return &logService{
		logRepo: logRepo,
	}
}

func (s *logService) SaveActivity(ctx context.Context, log *domain.ActivityLog) error {
	return s.logRepo.Save(ctx, log)
}
