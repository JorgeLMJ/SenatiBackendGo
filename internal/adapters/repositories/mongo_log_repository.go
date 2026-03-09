package repositories

import (
	"context"
	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"

	"go.mongodb.org/mongo-driver/mongo"
)

type mongoLogRepository struct {
	collection *mongo.Collection
}

func NewMongoLogRepository(db *mongo.Database) ports.LogRepository {
	return &mongoLogRepository{
		collection: db.Collection("activity_logs"),
	}
}

func (r *mongoLogRepository) Save(ctx context.Context, log *domain.ActivityLog) error {
	_, err := r.collection.InsertOne(ctx, log)
	return err
}
