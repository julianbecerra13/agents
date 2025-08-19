package validation

import "testing"

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{"email válido", "test@example.com", false},
		{"email válido con subdominios", "user@mail.example.com", false},
		{"email vacío", "", true},
		{"sin @", "testexample.com", true},
		{"sin dominio", "test@", true},
		{"sin usuario", "@example.com", true},
		{"formato inválido", "test@@example.com", true},
		{"muy largo", string(make([]byte, 260)) + "@example.com", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmail(tt.email)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"contraseña válida", "MiContraseña123!", false},
		{"contraseña válida 2", "Password1@", false},
		{"vacía", "", true},
		{"muy corta", "Pass1!", true},
		{"sin mayúscula", "password123!", true},
		{"sin minúscula", "PASSWORD123!", true},
		{"sin número", "Password!", true},
		{"sin especial", "Password123", true},
		{"muy larga", string(make([]byte, 101)), true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		name     string
		userName string
		wantErr  bool
	}{
		{"nombre válido", "Juan Pérez", false},
		{"nombre con acentos", "José María", false},
		{"nombre con guión", "Ana-Sofía", false},
		{"nombre con apostrofe", "O'Connor", false},
		{"vacío", "", true},
		{"solo espacios", "   ", true},
		{"muy corto", "J", true},
		{"muy largo", string(make([]byte, 101)), true},
		{"con números", "Juan123", true},
		{"con símbolos", "Juan@Pérez", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.userName)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}