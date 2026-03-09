package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// SecretKey es la llave maestra para firmar los tokens.
// OJO: En un entorno real de producción, esto debería venir de un archivo .env
var SecretKey = []byte("mi_clave_super_secreta_anti_plagio_123")

// GenerateToken crea un token con el ID del usuario y su rol (alumno/profesor)
func GenerateToken(userID string, role string) (string, error) {
	// Definimos los datos (Claims) que irán dentro del token
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 4).Unix(), // El token expira en 4 horas (suficiente para el examen)
	}

	// Creamos el token con el algoritmo HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Lo firmamos con nuestra llave secreta
	return token.SignedString(SecretKey)
}

// ValidateToken revisa si un token recibido en una petición es válido y no ha expirado
func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validamos que nadie haya alterado el algoritmo de firma
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return SecretKey, nil
	})

	if err != nil {
		return nil, err
	}

	// Extraemos los datos si el token es válido
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("token inválido")
}
