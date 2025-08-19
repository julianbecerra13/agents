package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name:           "health check exitoso",
			method:         "GET",
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var response HealthResponse
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("Error al decodificar respuesta: %v", err)
				}
				if response.Status != "ok" {
					t.Errorf("Status = %s, esperado ok", response.Status)
				}
				if response.Service != "auth" {
					t.Errorf("Service = %s, esperado auth", response.Service)
				}
				if response.Timestamp.IsZero() {
					t.Error("Timestamp no debe estar vacío")
				}
			},
		},
		{
			name:           "método no permitido",
			method:         "POST",
			expectedStatus: http.StatusMethodNotAllowed,
			checkResponse:  nil,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/healthz", nil)
			rr := httptest.NewRecorder()
			
			HealthHandler(rr, req)
			
			if rr.Code != tt.expectedStatus {
				t.Errorf("Status code = %d, esperado %d", rr.Code, tt.expectedStatus)
			}
			
			if tt.checkResponse != nil {
				tt.checkResponse(t, rr.Body.Bytes())
			}
		})
	}
}