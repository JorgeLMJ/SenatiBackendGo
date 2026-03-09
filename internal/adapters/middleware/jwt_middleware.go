package middleware

import (
	"net/http"
	"strings"

	"examSenati/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// RequireAuth es el middleware que intercepta las peticiones y exige un token válido
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Buscamos el token en la cabecera (Header) de la petición
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Acceso denegado: Falta el token"})
			return
		}

		// 2. El estándar dice que el token viene así: "Bearer eyJhbGci..."
		// Lo separamos para quedarnos solo con el código del token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Formato de token inválido"})
			return
		}
		tokenString := parts[1]

		// 3. Validamos el token usando nuestra utilidad pkg/jwt
		claims, err := jwt.ValidateToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token inválido o expirado"})
			return
		}

		// 4. Si el token es válido, guardamos los datos del usuario en la memoria de la petición
		// Así, si el controlador necesita saber si es "profesor" o "alumno", ya lo tiene.
		c.Set("userID", claims["user_id"])
		c.Set("role", claims["role"])

		// 5. Le decimos a Gin: "Todo en orden, déjalo pasar a la ruta que pidió"
		c.Next()
	}
}
