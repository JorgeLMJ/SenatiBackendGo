package repositories

import (
	"context"

	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type mongoQuestionRepository struct {
	collection *mongo.Collection
}

// NewMongoQuestionRepository es el constructor para la colección "questions"
func NewMongoQuestionRepository(db *mongo.Database) ports.QuestionRepository {
	return &mongoQuestionRepository{
		collection: db.Collection("questions"),
	}
}

// Save inserta una nueva pregunta en MongoDB
func (r *mongoQuestionRepository) Save(ctx context.Context, question *domain.Question) error {
	_, err := r.collection.InsertOne(ctx, question)
	return err
}

// FindByExamID trae todas las preguntas que pertenezcan a un examen específico
func (r *mongoQuestionRepository) FindByExamID(ctx context.Context, examID string) ([]domain.Question, error) {
	var questions []domain.Question

	// Filtramos por "exam_id"
	filter := bson.M{"exam_id": examID}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx) // Siempre cerramos el cursor para liberar memoria

	// Decodificamos todos los resultados en nuestro slice (array) de preguntas
	if err = cursor.All(ctx, &questions); err != nil {
		return nil, err
	}

	return questions, nil
}
