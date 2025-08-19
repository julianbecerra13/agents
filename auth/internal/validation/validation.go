package validation

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	nameRegex  = regexp.MustCompile(`^[a-zA-ZáéíóúÁÉÍÓÚñÑ\s\-']+$`)
)

// ValidateEmail valida el formato del email
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("el correo electrónico es obligatorio")
	}
	
	if len(email) > 254 {
		return fmt.Errorf("el correo electrónico es demasiado largo")
	}
	
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("el formato del correo electrónico es inválido")
	}
	
	return nil
}

// ValidatePassword valida que la contraseña cumpla los criterios de seguridad
func ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("la contraseña es obligatoria")
	}
	
	if len(password) < 8 {
		return fmt.Errorf("la contraseña debe tener al menos 8 caracteres")
	}
	
	if len(password) > 100 {
		return fmt.Errorf("la contraseña es demasiado larga")
	}
	
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)
	
	if !hasUpper {
		return fmt.Errorf("la contraseña debe contener al menos una letra mayúscula")
	}
	
	if !hasLower {
		return fmt.Errorf("la contraseña debe contener al menos una letra minúscula")
	}
	
	if !hasDigit {
		return fmt.Errorf("la contraseña debe contener al menos un número")
	}
	
	if !hasSpecial {
		return fmt.Errorf("la contraseña debe contener al menos un carácter especial")
	}
	
	return nil
}

// ValidateName valida el nombre del usuario
func ValidateName(name string) error {
	name = strings.TrimSpace(name)
	
	if name == "" {
		return fmt.Errorf("el nombre es obligatorio")
	}
	
	if len(name) < 2 {
		return fmt.Errorf("el nombre debe tener al menos 2 caracteres")
	}
	
	if len(name) > 100 {
		return fmt.Errorf("el nombre es demasiado largo")
	}
	
	if !nameRegex.MatchString(name) {
		return fmt.Errorf("el nombre contiene caracteres no válidos")
	}
	
	return nil
}