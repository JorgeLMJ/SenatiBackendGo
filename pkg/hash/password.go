package hash

import "golang.org/x/crypto/bcrypt"

// HashPassword toma una contraseña en texto plano y devuelve su versión encriptada
func HashPassword(password string) (string, error) {
	// El número 14 es el "costo" (la dificultad del algoritmo).
	// A mayor número, más seguro, pero más tarda en procesar. 14 es un buen balance.
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// CheckPasswordHash compara la contraseña que ingresa el usuario en el login con el hash de la base de datos
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
