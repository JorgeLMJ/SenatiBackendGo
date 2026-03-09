package handlers

import (
	"net/http"

	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService ports.UserService
}

// NewAuthHandler recibe el servicio de usuarios
func NewAuthHandler(userService ports.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

// Register maneja la petición POST para crear un nuevo usuario
func (h *AuthHandler) Register(c *gin.Context) {
	var user domain.User

	// BindJSON lee el cuerpo de la petición y lo convierte a nuestra estructura User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Llamamos a la lógica de negocio (el core)
	if err := h.userService.Register(c.Request.Context(), &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensaje": "Usuario registrado exitosamente"})
}

// Login maneja la petición POST para iniciar sesión
func (h *AuthHandler) Login(c *gin.Context) {
	// Creamos una estructura temporal solo para leer las credenciales del JSON
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Llamamos al servicio para que valide y genere el token
	token, err := h.userService.Login(c.Request.Context(), credentials.Email, credentials.Password)
	if err != nil {
		// Retornamos 401 Unauthorized si la clave o correo están mal
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// ¡Devolvemos el token JWT al frontend!
	c.JSON(http.StatusOK, gin.H{
		"mensaje": "Login exitoso",
		"token":   token,
	})
}
