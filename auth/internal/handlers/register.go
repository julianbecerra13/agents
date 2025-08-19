package handlers

import (
	"auth/internal/models"
	"auth/internal/storage"
	"auth/internal/validation"
	"encoding/json"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// RegisterHandler maneja el registro de usuarios
type RegisterHandler struct {
	storage *storage.MemoryStorage
}

// NewRegisterHandler crea un nuevo handler de registro
func NewRegisterHandler(storage *storage.MemoryStorage) *RegisterHandler {
	return &RegisterHandler{storage: storage}
}

// ServeHTTP implementa http.Handler
func (h *RegisterHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Formato JSON inválido", http.StatusBadRequest)
		return
	}
	
	// Sanitizar entradas
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	
	// Validar campos
	if err := validation.ValidateName(req.Name); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	if err := validation.ValidateEmail(req.Email); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	if err := validation.ValidatePassword(req.Password); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Hash de la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.sendError(w, "Error interno del servidor", http.StatusInternalServerError)
		return
	}
	
	// Crear usuario
	user, err := h.storage.CreateUser(req.Name, req.Email, string(hashedPassword))
	if err != nil {
		if strings.Contains(err.Error(), "ya está registrado") {
			h.sendError(w, err.Error(), http.StatusConflict)
		} else {
			h.sendError(w, "Error interno del servidor", http.StatusInternalServerError)
		}
		return
	}
	
	// Respuesta exitosa
	response := models.RegisterResponse{
		Message: "Usuario registrado exitosamente",
		UserID:  user.ID,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// sendError envía una respuesta de error en formato JSON
func (h *RegisterHandler) sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: message})
}