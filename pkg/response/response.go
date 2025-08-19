package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// JSON envía una respuesta JSON con el status code especificado
func JSON(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return err
	}
	
	return nil
}

// Error envía una respuesta de error JSON
func Error(w http.ResponseWriter, logger *slog.Logger, statusCode int, message string, details ...string) {
	errorResp := map[string]interface{}{
		"error":   http.StatusText(statusCode),
		"message": message,
	}

	// Agregar detalles adicionales si se proporcionan
	if len(details) > 0 {
		errorResp["details"] = details
	}

	// Log del error (sin incluir detalles sensibles)
	logger.Error("HTTP error response",
		"status_code", statusCode,
		"message", message,
	)

	if err := JSON(w, statusCode, errorResp); err != nil {
		logger.Error("Failed to encode error response", "error", err)
		// Fallback a respuesta de texto plano
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// BadRequest envía una respuesta 400 Bad Request
func BadRequest(w http.ResponseWriter, logger *slog.Logger, message string, details ...string) {
	Error(w, logger, http.StatusBadRequest, message, details...)
}

// Unauthorized envía una respuesta 401 Unauthorized
func Unauthorized(w http.ResponseWriter, logger *slog.Logger, message string) {
	Error(w, logger, http.StatusUnauthorized, message)
}

// Forbidden envía una respuesta 403 Forbidden
func Forbidden(w http.ResponseWriter, logger *slog.Logger, message string) {
	Error(w, logger, http.StatusForbidden, message)
}

// NotFound envía una respuesta 404 Not Found
func NotFound(w http.ResponseWriter, logger *slog.Logger, message string) {
	Error(w, logger, http.StatusNotFound, message)
}

// Conflict envía una respuesta 409 Conflict
func Conflict(w http.ResponseWriter, logger *slog.Logger, message string) {
	Error(w, logger, http.StatusConflict, message)
}

// InternalServerError envía una respuesta 500 Internal Server Error
func InternalServerError(w http.ResponseWriter, logger *slog.Logger, message string) {
	Error(w, logger, http.StatusInternalServerError, message)
}

// Success envía una respuesta de éxito con datos
func Success(w http.ResponseWriter, data interface{}) error {
	return JSON(w, http.StatusOK, data)
}

// Created envía una respuesta 201 Created con datos
func Created(w http.ResponseWriter, data interface{}) error {
	return JSON(w, http.StatusCreated, data)
}