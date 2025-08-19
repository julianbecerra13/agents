package storage

import (
	"strings"
	"testing"
)

func TestMemoryStorage_CreateUser(t *testing.T) {
	storage := NewMemoryStorage()
	
	// Test creación exitosa
	user, err := storage.CreateUser("Juan Pérez", "juan@example.com", "hashedpassword")
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	
	if user.Name != "Juan Pérez" {
		t.Errorf("Name = %s, esperado Juan Pérez", user.Name)
	}
	
	if user.Email != "juan@example.com" {
		t.Errorf("Email = %s, esperado juan@example.com", user.Email)
	}
	
	if user.ID != 1 {
		t.Errorf("ID = %d, esperado 1", user.ID)
	}
	
	// Test email duplicado
	_, err = storage.CreateUser("Ana García", "juan@example.com", "hashedpassword2")
	if err == nil {
		t.Error("Debería haber error por email duplicado")
	}
	
	if !strings.Contains(err.Error(), "ya está registrado") {
		t.Errorf("Mensaje de error incorrecto: %v", err)
	}
	
	// Test case insensitive
	_, err = storage.CreateUser("Carlos López", "JUAN@EXAMPLE.COM", "hashedpassword3")
	if err == nil {
		t.Error("Debería haber error por email duplicado (case insensitive)")
	}
}

func TestMemoryStorage_GetUserByEmail(t *testing.T) {
	storage := NewMemoryStorage()
	
	// Crear usuario
	createdUser, _ := storage.CreateUser("Juan Pérez", "juan@example.com", "hashedpassword")
	
	// Test búsqueda exitosa
	foundUser, err := storage.GetUserByEmail("juan@example.com")
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	
	if foundUser.ID != createdUser.ID {
		t.Errorf("ID = %d, esperado %d", foundUser.ID, createdUser.ID)
	}
	
	// Test búsqueda case insensitive
	foundUser, err = storage.GetUserByEmail("JUAN@EXAMPLE.COM")
	if err != nil {
		t.Fatalf("Error inesperado con mayúsculas: %v", err)
	}
	
	if foundUser.ID != createdUser.ID {
		t.Errorf("ID = %d, esperado %d", foundUser.ID, createdUser.ID)
	}
	
	// Test usuario no encontrado
	_, err = storage.GetUserByEmail("noexiste@example.com")
	if err == nil {
		t.Error("Debería haber error por usuario no encontrado")
	}
}

func TestMemoryStorage_GetUserCount(t *testing.T) {
	storage := NewMemoryStorage()
	
	// Inicialmente debería estar vacío
	if count := storage.GetUserCount(); count != 0 {
		t.Errorf("Count inicial = %d, esperado 0", count)
	}
	
	// Crear usuarios
	storage.CreateUser("Usuario 1", "user1@example.com", "hash1")
	storage.CreateUser("Usuario 2", "user2@example.com", "hash2")
	storage.CreateUser("Usuario 3", "user3@example.com", "hash3")
	
	if count := storage.GetUserCount(); count != 3 {
		t.Errorf("Count = %d, esperado 3", count)
	}
}