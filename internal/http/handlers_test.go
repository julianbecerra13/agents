package http

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"users-service/internal/core"
	"users-service/internal/store"
)

func TestHealthzHandler(t *testing.T) {
	// Setup
	userStore := store.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	server := NewServer(userStore, logger, 12)

	// Test
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	server.HealthzHandler(w, req)

	// Assertions
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response core.HealthResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !response.OK {
		t.Errorf("expected OK to be true, got false")
	}
}

func TestRegisterHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		contentType    string
		body           interface{}
		expectedStatus int
		expectedError  bool
	}{
		{
			name:        "successful registration",
			method:      http.MethodPost,
			contentType: "application/json",
			body: core.RegisterRequest{
				Name:     "Juan Pérez",
				Email:    "juan@example.com",
				Password: "Password123!",
			},
			expectedStatus: http.StatusCreated,
			expectedError:  false,
		},
		{
			name:           "wrong method",
			method:         http.MethodGet,
			contentType:    "application/json",
			body:           nil,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedError:  true,
		},
		{
			name:        "wrong content type",
			method:      http.MethodPost,
			contentType: "text/plain",
			body: core.RegisterRequest{
				Name:     "Juan Pérez",
				Email:    "juan@example.com",
				Password: "Password123!",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			contentType:    "application/json",
			body:           "invalid json",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:        "empty name",
			method:      http.MethodPost,
			contentType: "application/json",
			body: core.RegisterRequest{
				Name:     "",
				Email:    "juan@example.com",
				Password: "Password123!",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:        "invalid email",
			method:      http.MethodPost,
			contentType: "application/json",
			body: core.RegisterRequest{
				Name:     "Juan Pérez",
				Email:    "invalid-email",
				Password: "Password123!",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:        "weak password",
			method:      http.MethodPost,
			contentType: "application/json",
			body: core.RegisterRequest{
				Name:     "Juan Pérez",
				Email:    "juan@example.com",
				Password: "123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:        "duplicate email",
			method:      http.MethodPost,
			contentType: "application/json",
			body: core.RegisterRequest{
				Name:     "María García",
				Email:    "juan@example.com", // Same email as first test
				Password: "Password123!",
			},
			expectedStatus: http.StatusConflict,
			expectedError:  true,
		},
	}

	// Setup server
	userStore := store.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	server := NewServer(userStore, logger, 4) // Use lower bcrypt cost for faster tests

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Prepare request body
			var bodyBytes []byte
			if tt.body != nil {
				if str, ok := tt.body.(string); ok {
					bodyBytes = []byte(str)
				} else {
					var err error
					bodyBytes, err = json.Marshal(tt.body)
					if err != nil {
						t.Fatalf("failed to marshal request body: %v", err)
					}
				}
			}

			// Create request
			req := httptest.NewRequest(tt.method, "/v1/users/register", bytes.NewReader(bodyBytes))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			w := httptest.NewRecorder()

			// Execute
			server.RegisterHandler(w, req)

			// Assertions
			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
				t.Logf("Response body: %s", w.Body.String())
			}

			// Check response format
			var response map[string]interface{}
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if tt.expectedError {
				if _, exists := response["error"]; !exists {
					t.Errorf("expected error field in response")
				}
			} else {
				if _, exists := response["id"]; !exists {
					t.Errorf("expected id field in successful response")
				}
				if _, exists := response["message"]; !exists {
					t.Errorf("expected message field in successful response")
				}
			}
		})
	}
}

func TestGetUsersHandler(t *testing.T) {
	// Setup
	userStore := store.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	server := NewServer(userStore, logger, 12)

	tests := []struct {
		name           string
		method         string
		expectedStatus int
	}{
		{
			name:           "successful get stats",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "wrong method",
			method:         http.MethodPost,
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/v1/users/stats", nil)
			w := httptest.NewRecorder()

			server.GetUsersHandler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if _, exists := response["total_users"]; !exists {
					t.Errorf("expected total_users field in response")
				}
			}
		})
	}
}

func TestRegisterIntegration(t *testing.T) {
	// Setup
	userStore := store.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	server := NewServer(userStore, logger, 4)

	// Register first user
	user1 := core.RegisterRequest{
		Name:     "Usuario Uno",
		Email:    "usuario1@example.com",
		Password: "Password123!",
	}

	body1, _ := json.Marshal(user1)
	req1 := httptest.NewRequest(http.MethodPost, "/v1/users/register", bytes.NewReader(body1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()

	server.RegisterHandler(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("first registration failed with status %d", w1.Code)
	}

	// Register second user
	user2 := core.RegisterRequest{
		Name:     "Usuario Dos",
		Email:    "usuario2@example.com",
		Password: "Password456!",
	}

	body2, _ := json.Marshal(user2)
	req2 := httptest.NewRequest(http.MethodPost, "/v1/users/register", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()

	server.RegisterHandler(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("second registration failed with status %d", w2.Code)
	}

	// Check stats
	req3 := httptest.NewRequest(http.MethodGet, "/v1/users/stats", nil)
	w3 := httptest.NewRecorder()

	server.GetUsersHandler(w3, req3)

	if w3.Code != http.StatusOK {
		t.Fatalf("stats request failed with status %d", w3.Code)
	}

	var stats map[string]interface{}
	if err := json.NewDecoder(w3.Body).Decode(&stats); err != nil {
		t.Fatalf("failed to decode stats response: %v", err)
	}

	totalUsers, ok := stats["total_users"].(float64)
	if !ok {
		t.Fatalf("total_users is not a number")
	}

	if int(totalUsers) != 2 {
		t.Errorf("expected 2 users, got %d", int(totalUsers))
	}

	// Try to register duplicate email
	user3 := core.RegisterRequest{
		Name:     "Usuario Tres",
		Email:    "usuario1@example.com", // Duplicate email
		Password: "Password789!",
	}

	body3, _ := json.Marshal(user3)
	req4 := httptest.NewRequest(http.MethodPost, "/v1/users/register", bytes.NewReader(body3))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()

	server.RegisterHandler(w4, req4)

	if w4.Code != http.StatusConflict {
		t.Errorf("expected conflict status for duplicate email, got %d", w4.Code)
	}
}