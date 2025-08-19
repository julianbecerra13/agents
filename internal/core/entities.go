package core

import (
	"time"
)

// User representa un usuario en el sistema
type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // No incluir en JSON por seguridad
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest representa la solicitud de registro de usuario
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterResponse representa la respuesta exitosa de registro
type RegisterResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	Message   string    `json:"message"`
}

// ErrorResponse representa una respuesta de error
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// HealthResponse representa la respuesta del endpoint de salud
type HealthResponse struct {
	OK bool `json:"ok"`
}