package ports

import (
	"context"
	"examSenati/internal/core/domain"
)

// UserRepository define las reglas para interactuar con la tabla de usuarios
type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

// QuestionRepository define las reglas para interactuar con la tabla de preguntas
type QuestionRepository interface {
	Save(ctx context.Context, question *domain.Question) error
	FindByExamID(ctx context.Context, examID string) ([]domain.Question, error)
}
