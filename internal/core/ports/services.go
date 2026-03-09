package ports

import (
	"context"
	"examSenati/internal/core/domain"
)

// UserService define los casos de uso para los usuarios (login, registro)
type UserService interface {
	Register(ctx context.Context, user *domain.User) error
	// Login recibe email y password, y si todo es correcto, devuelve un Token JWT
	Login(ctx context.Context, email, password string) (string, error)
}

// QuestionService define los casos de uso para los exámenes
type QuestionService interface {
	CreateQuestion(ctx context.Context, question *domain.Question) error
	GetQuestionsByExam(ctx context.Context, examID string) ([]domain.Question, error)
}
