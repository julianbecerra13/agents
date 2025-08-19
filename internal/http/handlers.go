package http

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"users-service/internal/core"
	"users-service/internal/store"
	"users-service/internal/validation"
	"users-service/pkg/response"
)

// Server contiene las dependencias para los handlers
type Server struct {
	store      *store.MemoryStore
	logger     *slog.Logger
	bcryptCost int
}

// NewServer crea una nueva instancia del servidor
func NewServer(store *store.MemoryStore, logger *slog.Logger, bcryptCost int) *Server {
	return &Server{
		store:      store,
		logger:     logger,
		bcryptCost: bcryptCost,
	}
}

// HealthzHandler maneja el endpoint de salud del servicio
func (s *Server) HealthzHandler(w http.ResponseWriter, r *http.Request) {
	healthResp := core.HealthResponse{OK: true}

	if err := response.Success(w, healthResp); err != nil {
		s.logger.Error("Failed to encode health response", "error", err)
	}
}

// RegisterHandler maneja el registro de nuevos usuarios
func (s *Server) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// Solo aceptar método POST
	if r.Method != http.MethodPost {
		response.Error(w, s.logger, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	// Verificar Content-Type
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" {
		response.BadRequest(w, s.logger, "Content-Type debe ser application/json")
		return
	}

	// Decodificar la solicitud
	var req core.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, s.logger, "JSON inválido en el cuerpo de la solicitud")
		return
	}

	// Sanitizar entradas
	req.Name = validation.SanitizeName(req.Name)
	req.Email = validation.SanitizeEmail(req.Email)

	// Validar la solicitud
	if validationErrors := validation.ValidateRegistrationRequest(req.Name, req.Email, req.Password); validationErrors.HasErrors() {
		var details []string
		for _, err := range validationErrors {
			details = append(details, err.Message)
		}
		response.BadRequest(w, s.logger, "Datos de entrada inválidos", details...)
		return
	}

	// Validar que la contraseña no contenga la parte local del email
	if err := validation.ValidatePasswordNotContainingEmail(req.Email, req.Password); err != nil {
		response.BadRequest(w, s.logger, err.Error())
		return
	}

	// Verificar si el email ya existe
	if s.store.EmailExists(req.Email) {
		response.Conflict(w, s.logger, "Este correo electrónico ya está registrado")
		return
	}

	// Generar hash de la contraseña
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.bcryptCost)
	if err != nil {
		s.logger.Error("Failed to hash password", "error", err)
		response.InternalServerError(w, s.logger, "Error interno del servidor")
		return
	}

	// Generar ID único para el usuario
	userID, err := generateUserID()
	if err != nil {
		s.logger.Error("Failed to generate user ID", "error", err)
		response.InternalServerError(w, s.logger, "Error interno del servidor")
		return
	}

	// Crear usuario
	user := &core.User{
		ID:           userID,
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now().UTC(),
	}

	// Guardar en el store
	if err := s.store.CreateUser(user); err != nil {
		if err == store.ErrEmailExists {
			response.Conflict(w, s.logger, "Este correo electrónico ya está registrado")
			return
		}
		s.logger.Error("Failed to create user", "error", err)
		response.InternalServerError(w, s.logger, "Error interno del servidor")
		return
	}

	// Crear respuesta exitosa
	registerResp := core.RegisterResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		Message:   "Usuario registrado exitosamente",
	}

	// Log de éxito (sin datos sensibles)
	s.logger.Info("User registered successfully",
		"user_id", user.ID,
		"email", user.Email,
		"name", user.Name,
	)

	if err := response.Created(w, registerResp); err != nil {
		s.logger.Error("Failed to encode register response", "error", err)
	}
}

// GetUsersHandler maneja la obtención de estadísticas de usuarios (para debug/testing)
func (s *Server) GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	// Solo aceptar método GET
	if r.Method != http.MethodGet {
		response.Error(w, s.logger, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	count := s.store.GetUserCount()
	stats := map[string]interface{}{
		"total_users": count,
		"timestamp":   time.Now().UTC(),
	}

	if err := response.Success(w, stats); err != nil {
		s.logger.Error("Failed to encode users stats response", "error", err)
	}
}

// generateUserID genera un ID único para el usuario
func generateUserID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}
