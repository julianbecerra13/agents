package storage

import (
	"auth/internal/models"
	"fmt"
	"strings"
	"sync"
	"time"
)

// MemoryStorage almacena usuarios en memoria
type MemoryStorage struct {
	users  map[string]*models.User // key: email
	nextID int
	mutex  sync.RWMutex
}

// NewMemoryStorage crea una nueva instancia de almacenamiento en memoria
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:  make(map[string]*models.User),
		nextID: 1,
	}
}

// CreateUser crea un nuevo usuario
func (s *MemoryStorage) CreateUser(name, email, hashedPassword string) (*models.User, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	// Verificar si el email ya existe
	if _, exists := s.users[strings.ToLower(email)]; exists {
		return nil, fmt.Errorf("este correo ya está registrado")
	}
	
	user := &models.User{
		ID:        s.nextID,
		Name:      name,
		Email:     email,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
	}
	
	s.users[strings.ToLower(email)] = user
	s.nextID++
	
	return user, nil
}

// GetUserByEmail obtiene un usuario por email
func (s *MemoryStorage) GetUserByEmail(email string) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	user, exists := s.users[strings.ToLower(email)]
	if !exists {
		return nil, fmt.Errorf("usuario no encontrado")
	}
	
	return user, nil
}

// GetUserCount obtiene el número total de usuarios
func (s *MemoryStorage) GetUserCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	return len(s.users)
}