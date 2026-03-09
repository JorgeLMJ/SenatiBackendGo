package handlers

import (
	"net/http"

	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"

	"github.com/gin-gonic/gin"
)

type QuestionHandler struct {
	questionService ports.QuestionService
}

func NewQuestionHandler(questionService ports.QuestionService) *QuestionHandler {
	return &QuestionHandler{
		questionService: questionService,
	}
}

// CreateQuestion maneja la petición POST para guardar una pregunta
func (h *QuestionHandler) CreateQuestion(c *gin.Context) {
	var question domain.Question

	if err := c.ShouldBindJSON(&question); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	if err := h.questionService.CreateQuestion(c.Request.Context(), &question); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la pregunta"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensaje": "Pregunta creada exitosamente"})
}

// GetQuestions maneja la petición GET para obtener las preguntas de un examen
func (h *QuestionHandler) GetQuestions(c *gin.Context) {
	// Extraemos el ID del examen desde la URL (ej. /api/examenes/123/preguntas)
	examID := c.Param("exam_id")

	questions, err := h.questionService.GetQuestionsByExam(c.Request.Context(), examID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener las preguntas"})
		return
	}

	c.JSON(http.StatusOK, questions)
}
