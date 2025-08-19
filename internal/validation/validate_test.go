package validation

import (
	"testing"
)

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid email",
			email:       "user@example.com",
			expectError: false,
		},
		{
			name:        "valid email with subdomain",
			email:       "user@mail.example.com",
			expectError: false,
		},
		{
			name:        "empty email",
			email:       "",
			expectError: true,
			errorMsg:    "el correo electrónico es obligatorio",
		},
		{
			name:        "email without @",
			email:       "userexample.com",
			expectError: true,
			errorMsg:    "el formato del correo electrónico es inválido",
		},
		{
			name:        "email without domain",
			email:       "user@",
			expectError: true,
			errorMsg:    "el formato del correo electrónico es inválido",
		},
		{
			name:        "email without local part",
			email:       "@example.com",
			expectError: true,
			errorMsg:    "el formato del correo electrónico es inválido",
		},
		{
			name:        "email with spaces",
			email:       " user@example.com ",
			expectError: false, // Should be trimmed and valid
		},
		{
			name:        "very long email",
			email:       "verylongemailaddressthatexceedsthemaximumlengthof254charactersaccordingtoemailstandardsandspecificationsthatmustbecheckedproperlyinordertopreventsecurityissuesandperformanceproblemswhendealingwithextremelylongemailaddresse@verylongdomainnamethatisalsotoolongandexceedsthemaximumlengthallowedforemailaddressesaccordingtoemailstandardsandspecificationsandthisshouldbemorethan254characterstotalforemail.com",
			expectError: true,
			errorMsg:    "el correo electrónico es demasiado largo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmail(tt.email)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if !containsString(err.Error(), tt.errorMsg) {
					t.Errorf("expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name        string
		password    string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid password",
			password:    "Password123!",
			expectError: false,
		},
		{
			name:        "empty password",
			password:    "",
			expectError: true,
			errorMsg:    "la contraseña es obligatoria",
		},
		{
			name:        "too short password",
			password:    "Pass1!",
			expectError: true,
			errorMsg:    "debe tener al menos 8 caracteres",
		},
		{
			name:        "no uppercase",
			password:    "password123!",
			expectError: true,
			errorMsg:    "al menos una letra mayúscula",
		},
		{
			name:        "no lowercase",
			password:    "PASSWORD123!",
			expectError: true,
			errorMsg:    "al menos una letra minúscula",
		},
		{
			name:        "no number",
			password:    "Password!",
			expectError: true,
			errorMsg:    "al menos un número",
		},
		{
			name:        "no special character",
			password:    "Password123",
			expectError: true,
			errorMsg:    "al menos un carácter especial",
		},
		{
			name:        "too long password",
			password:    "Password123!" + string(make([]byte, 120)),
			expectError: true,
			errorMsg:    "demasiado larga",
		},
		{
			name:        "minimum valid password",
			password:    "Passw0rd!",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if !containsString(err.Error(), tt.errorMsg) {
					t.Errorf("expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		name        string
		userName    string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid name",
			userName:    "Juan Pérez",
			expectError: false,
		},
		{
			name:        "valid name with accents",
			userName:    "María José",
			expectError: false,
		},
		{
			name:        "empty name",
			userName:    "",
			expectError: true,
			errorMsg:    "el nombre es obligatorio",
		},
		{
			name:        "name with only spaces",
			userName:    "   ",
			expectError: true,
			errorMsg:    "no puede estar vacío",
		},
		{
			name:        "too short name",
			userName:    "A",
			expectError: true,
			errorMsg:    "debe tener al menos 2 caracteres",
		},
		{
			name:        "too long name",
			userName:    string(make([]byte, 101)),
			expectError: true,
			errorMsg:    "demasiado largo",
		},
		{
			name:        "name with numbers",
			userName:    "Juan123",
			expectError: true,
			errorMsg:    "solo puede contener letras",
		},
		{
			name:        "valid name with hyphen",
			userName:    "Ana-María",
			expectError: false,
		},
		{
			name:        "valid name with apostrophe",
			userName:    "O'Connor",
			expectError: false,
		},
		{
			name:        "name with special characters",
			userName:    "Juan@Email",
			expectError: true,
			errorMsg:    "solo puede contener letras",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.userName)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if !containsString(err.Error(), tt.errorMsg) {
					t.Errorf("expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestValidateRegistrationRequest(t *testing.T) {
	tests := []struct {
		name        string
		userName    string
		email       string
		password    string
		expectErrors int
	}{
		{
			name:         "all valid",
			userName:     "Juan Pérez",
			email:        "juan@example.com",
			password:     "Password123!",
			expectErrors: 0,
		},
		{
			name:         "all invalid",
			userName:     "",
			email:        "invalid-email",
			password:     "123",
			expectErrors: 3,
		},
		{
			name:         "only name invalid",
			userName:     "",
			email:        "valid@example.com",
			password:     "Password123!",
			expectErrors: 1,
		},
		{
			name:         "only email invalid",
			userName:     "Valid Name",
			email:        "invalid-email",
			password:     "Password123!",
			expectErrors: 1,
		},
		{
			name:         "only password invalid",
			userName:     "Valid Name",
			email:        "valid@example.com",
			password:     "weak",
			expectErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateRegistrationRequest(tt.userName, tt.email, tt.password)
			
			if len(errors) != tt.expectErrors {
				t.Errorf("expected %d errors, got %d: %v", tt.expectErrors, len(errors), errors)
			}
		})
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "trim spaces",
			input:    "  Juan Pérez  ",
			expected: "Juan Pérez",
		},
		{
			name:     "normalize multiple spaces",
			input:    "Juan    Pérez",
			expected: "Juan Pérez",
		},
		{
			name:     "trim and normalize",
			input:    "  Juan    Pérez  ",
			expected: "Juan Pérez",
		},
		{
			name:     "no change needed",
			input:    "Juan Pérez",
			expected: "Juan Pérez",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeName(tt.input)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestSanitizeEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "trim and lowercase",
			input:    "  USER@EXAMPLE.COM  ",
			expected: "user@example.com",
		},
		{
			name:     "only lowercase",
			input:    "USER@EXAMPLE.COM",
			expected: "user@example.com",
		},
		{
			name:     "only trim",
			input:    "  user@example.com  ",
			expected: "user@example.com",
		},
		{
			name:     "no change needed",
			input:    "user@example.com",
			expected: "user@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeEmail(tt.input)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

// Helper function to check if a string contains another string
func containsString(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && 
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())
}