package services

import (
	"context"
	"errors"
	"time"

	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"
	"examSenati/pkg/hash"
	"examSenati/pkg/jwt"
)

// authService implementa la interfaz ports.UserService
type authService struct {
	userRepo ports.UserRepository
}

// NewAuthService es el constructor. Recibe el repositorio (la conexión a Mongo)
func NewAuthService(userRepo ports.UserRepository) ports.UserService {
	return &authService{
		userRepo: userRepo,
	}
}

// Register encripta la contraseña y guarda al usuario
func (s *authService) Register(ctx context.Context, user *domain.User) error {
	// 1. Verificamos si el correo ya existe
	_, err := s.userRepo.FindByEmail(ctx, user.Email)
	if err == nil {
		return errors.New("el correo ya está registrado")
	}

	// 2. Encriptamos la contraseña
	hashedPassword, err := hash.HashPassword(user.Password)
	if err != nil {
		return errors.New("error al encriptar la contraseña")
	}

	// 3. Actualizamos los datos del usuario antes de guardar
	user.Password = hashedPassword
	user.CreatedAt = time.Now()

	// 4. Lo guardamos en la base de datos
	return s.userRepo.Save(ctx, user)
}

// Login verifica credenciales y devuelve un token JWT
func (s *authService) Login(ctx context.Context, email, password string) (string, error) {
	// 1. Buscamos al usuario por su correo
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("credenciales incorrectas")
	}

	// 2. Comparamos la contraseña ingresada con el hash de la base de datos
	if !hash.CheckPasswordHash(password, user.Password) {
		return "", errors.New("credenciales incorrectas") // Mismo mensaje por seguridad
	}

	// 3. Generamos el token JWT si todo está correcto
	token, err := jwt.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", errors.New("error al generar el token de acceso")
	}

	return token, nil
}
