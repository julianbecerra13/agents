package validation

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

// ValidationError representa un error de validación
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationErrors representa múltiples errores de validación
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return ""
	}
	
	var messages []string
	for _, err := range ve {
		messages = append(messages, err.Error())
	}
	return strings.Join(messages, "; ")
}

func (ve ValidationErrors) HasErrors() bool {
	return len(ve) > 0
}

// ValidateEmail valida el formato del email
func ValidateEmail(email string) error {
	if email == "" {
		return ValidationError{Field: "email", Message: "el correo electrónico es obligatorio"}
	}

	// Limpiar espacios
	email = strings.TrimSpace(email)
	
	// Verificar longitud máxima
	if len(email) > 254 {
		return ValidationError{Field: "email", Message: "el correo electrónico es demasiado largo (máximo 254 caracteres)"}
	}

	// Usar la función estándar de Go para validar el formato
	_, err := mail.ParseAddress(email)
	if err != nil {
		return ValidationError{Field: "email", Message: "el formato del correo electrónico es inválido"}
	}

	return nil
}

// ValidatePassword valida que la contraseña cumpla los criterios de seguridad
func ValidatePassword(password string) error {
	if password == "" {
		return ValidationError{Field: "password", Message: "la contraseña es obligatoria"}
	}

	// Verificar longitud mínima
	if len(password) < 8 {
		return ValidationError{Field: "password", Message: "la contraseña debe tener al menos 8 caracteres"}
	}

	// Verificar longitud máxima (para prevenir ataques DoS)
	if len(password) > 128 {
		return ValidationError{Field: "password", Message: "la contraseña es demasiado larga (máximo 128 caracteres)"}
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	// Caracteres especiales permitidos
	specialChars := "!@#$%^&*()_+-=[]{}|;:,.<>?"

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case strings.ContainsRune(specialChars, char):
			hasSpecial = true
		}
	}

	var errors []string
	if !hasUpper {
		errors = append(errors, "al menos una letra mayúscula")
	}
	if !hasLower {
		errors = append(errors, "al menos una letra minúscula")
	}
	if !hasNumber {
		errors = append(errors, "al menos un número")
	}
	if !hasSpecial {
		errors = append(errors, "al menos un carácter especial (!@#$%^&*()_+-=[]{}|;:,.<>?)")
	}

	if len(errors) > 0 {
		message := "la contraseña debe contener: " + strings.Join(errors, ", ")
		return ValidationError{Field: "password", Message: message}
	}

	return nil
}

// ValidateName valida el nombre del usuario
func ValidateName(name string) error {
	if name == "" {
		return ValidationError{Field: "name", Message: "el nombre es obligatorio"}
	}

	// Limpiar espacios al inicio y final
	name = strings.TrimSpace(name)
	
	if name == "" {
		return ValidationError{Field: "name", Message: "el nombre no puede estar vacío"}
	}

	// Verificar longitud mínima
	if len(name) < 2 {
		return ValidationError{Field: "name", Message: "el nombre debe tener al menos 2 caracteres"}
	}

	// Verificar longitud máxima
	if len(name) > 100 {
		return ValidationError{Field: "name", Message: "el nombre es demasiado largo (máximo 100 caracteres)"}
	}

	// Validar que solo contenga letras, espacios, guiones y apostrofes
	validNameRegex := regexp.MustCompile(`^[a-zA-ZÀ-ÿñÑ\s\-']+$`)
	if !validNameRegex.MatchString(name) {
		return ValidationError{Field: "name", Message: "el nombre solo puede contener letras, espacios, guiones y apostrofes"}
	}

	return nil
}

// ValidateRegistrationRequest valida una solicitud completa de registro
func ValidateRegistrationRequest(name, email, password string) ValidationErrors {
	var errors ValidationErrors

	if err := ValidateName(name); err != nil {
		if ve, ok := err.(ValidationError); ok {
			errors = append(errors, ve)
		}
	}

	if err := ValidateEmail(email); err != nil {
		if ve, ok := err.(ValidationError); ok {
			errors = append(errors, ve)
		}
	}

	if err := ValidatePassword(password); err != nil {
		if ve, ok := err.(ValidationError); ok {
			errors = append(errors, ve)
		}
	}

	return errors
}

// SanitizeName limpia y normaliza el nombre
func SanitizeName(name string) string {
	// Remover espacios extra al inicio y final
	name = strings.TrimSpace(name)
	
	// Normalizar espacios múltiples a uno solo
	spaceRegex := regexp.MustCompile(`\s+`)
	name = spaceRegex.ReplaceAllString(name, " ")
	
	return name
}

// SanitizeEmail limpia y normaliza el email
func SanitizeEmail(email string) string {
	// Remover espacios y convertir a minúsculas
	return strings.ToLower(strings.TrimSpace(email))
}

var ErrPasswordContainsEmailLocal = errors.New("la contraseña no puede contener la parte local del email")

func ValidatePasswordNotContainingEmail(email, password string) error {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) < 1 || parts[0] == "" {
		return nil // sin local-part, no validamos esta regla
	}
	local := strings.ToLower(parts[0])
	pw := strings.ToLower(password)

	// Evitar falsos positivos con locales muy cortos
	if len(local) >= 3 && strings.Contains(pw, local) {
		return ErrPasswordContainsEmailLocal
	}
	return nil
}