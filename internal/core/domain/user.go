package domain

import "time"

// User representa a un alumno o a un profesor en el sistema
type User struct {
	ID        string    `bson:"_id,omitempty" json:"id"`
	Name      string    `bson:"name" json:"name"`
	Email     string    `bson:"email" json:"email"`
	Password  string    `bson:"password" json:"password"` // El guion "-" evita que la contraseña viaje al frontend
	Role      string    `bson:"role" json:"role"`         // Puede ser "alumno" o "profesor"
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}
