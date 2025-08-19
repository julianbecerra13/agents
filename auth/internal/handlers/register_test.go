package handlers

import (
	"auth/internal/storage"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterHandler_ServeHTTP(t *testing.T) {
	store := storage.NewMemoryStorage()
	handler := NewRegisterHandler(store)
	
	tests := []struct {
		name           string
		method         string
		body           interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name:   "registro exitoso",
			method: "POST",
			body: map[string]string{
				"name":     "Juan Pérez",
				"email":    "juan@example.com",
				"password": "MiContraseña123!",
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response["message"] != "Usuario registrado exitosamente" {
					t.Errorf("Mensaje incorrecto: %v", response["message"])
				}
				if response["user_id"] == nil {
					t.Error("user_id no debe ser nil")
				}
			},
		},
		{
			name:   "email duplicado",
			method: "POST",
			body: map[string]string{
				"name":     "Juan Pérez",
				"email":    "juan@example.com", // mismo email del test anterior
				"password": "MiContraseña123!",
			},
			expectedStatus: http.StatusConflict,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response["error"] == nil {
					t.Error("Debe haber un error")
				}
			},
		},
		{
			name:   "contraseña inválida",
			method: "POST",
			body: map[string]string{
				"name":     "Ana García",
				"email":    "ana@example.com",
				"password": "123", // contraseña muy débil
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response["error"] == nil {
					t.Error("Debe haber un error")
				}
			},
		},
		{
			name:   "email inválido",
			method: "POST",
			body: map[string]string{
				"name":     "Carlos López",
				"email":    "email-inválido",
				"password": "MiContraseña123!",
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response["error"] == nil {
					t.Error("Debe haber un error")
				}
			},
		},
		{
			name:   "nombre vacío",
			method: "POST",
			body: map[string]string{
				"name":     "",
				"email":    "test@example.com",
				"password": "MiContraseña123!",
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response["error"] == nil {
					t.Error("Debe haber un error")
				}
			},
		},
		{
			name:           "método no permitido",
			method:         "GET",
			body:           nil,
			expectedStatus: http.StatusMethodNotAllowed,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response["error"] == nil {
					t.Error("Debe haber un error")
				}
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			if tt.body != nil {
				var err error
				body, err = json.Marshal(tt.body)
				if err != nil {
					t.Fatalf("Error al codificar body: %v", err)
				}
			}
			
			req := httptest.NewRequest(tt.method, "/v1/users/register", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)
			
			if rr.Code != tt.expectedStatus {
				t.Errorf("Status code = %d, esperado %d", rr.Code, tt.expectedStatus)
			}
			
			if tt.checkResponse != nil {
				tt.checkResponse(t, rr.Body.Bytes())
			}
		})
	}
}