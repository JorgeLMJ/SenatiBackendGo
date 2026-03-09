package repositories

import (
	"context"
	"errors"

	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// mongoUserRepository es la estructura que implementa la interfaz UserRepository
type mongoUserRepository struct {
	collection *mongo.Collection
}

// NewMongoUserRepository es el constructor. Recibe la base de datos y elige la colección "users"
func NewMongoUserRepository(db *mongo.Database) ports.UserRepository {
	return &mongoUserRepository{
		collection: db.Collection("users"),
	}
}

// Save inserta un nuevo usuario en MongoDB
func (r *mongoUserRepository) Save(ctx context.Context, user *domain.User) error {
	_, err := r.collection.InsertOne(ctx, user)
	return err
}

// FindByEmail busca un usuario por su correo electrónico
func (r *mongoUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User

	// Filtramos por el campo "email"
	filter := bson.M{"email": email}

	err := r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("usuario no encontrado")
		}
		return nil, err
	}

	return &user, nil
}
