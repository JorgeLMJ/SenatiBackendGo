package services

import (
	"context"

	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"
)

type questionService struct {
	questionRepo ports.QuestionRepository
}

func NewQuestionService(questionRepo ports.QuestionRepository) ports.QuestionService {
	return &questionService{
		questionRepo: questionRepo,
	}
}

func (s *questionService) CreateQuestion(ctx context.Context, question *domain.Question) error {
	// Aquí podrías agregar validaciones futuras, por ejemplo:
	// "Asegurarse de que el texto de la pregunta no esté vacío"
	return s.questionRepo.Save(ctx, question)
}

func (s *questionService) GetQuestionsByExam(ctx context.Context, examID string) ([]domain.Question, error) {
	return s.questionRepo.FindByExamID(ctx, examID)
}
