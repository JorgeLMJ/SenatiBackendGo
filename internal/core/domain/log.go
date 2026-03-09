package domain

import "time"

type ActivityLog struct {
	ID        string    `bson:"_id,omitempty" json:"id"`
	UserID    string    `bson:"user_id" json:"-"`   // Oculto del JSON, lo sacamos del Token
	Event     string    `bson:"event" json:"event"` // Esto es lo único que enviará Flutter
	Timestamp time.Time `bson:"timestamp" json:"-"` // Oculto, lo genera el servidor
}
