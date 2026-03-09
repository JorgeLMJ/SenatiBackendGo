package domain

// Question representa una pregunta dentro de un examen
type Question struct {
	ID            string   `bson:"_id,omitempty" json:"id"`
	ExamID        string   `bson:"exam_id" json:"exam_id"` // Para saber a qué examen pertenece
	Text          string   `bson:"text" json:"text"`
	Options       []string `bson:"options" json:"options"`  // Las alternativas (A, B, C, D)
	CorrectAnswer string   `bson:"correct_answer" json:"-"` // Oculto en el JSON para que el alumno no haga trampa
}
