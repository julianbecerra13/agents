package store

import (
	"errors"
	"sync"
	"users-service/internal/core"
)

var (
	ErrUserExists    = errors.New("user already exists")
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailExists   = errors.New("email already exists")
)

// MemoryStore implementa almacenamiento en memoria para usuarios
type MemoryStore struct {
	users     map[string]*core.User // ID -> User
	emails    map[string]string     // Email -> ID
	mu        sync.RWMutex
}

// NewMemoryStore crea una nueva instancia del store en memoria
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:  make(map[string]*core.User),
		emails: make(map[string]string),
	}
}

// CreateUser crea un nuevo usuario
func (s *MemoryStore) CreateUser(user *core.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Verificar si el email ya existe
	if _, exists := s.emails[user.Email]; exists {
		return ErrEmailExists
	}

	// Verificar si el ID ya existe
	if _, exists := s.users[user.ID]; exists {
		return ErrUserExists
	}

	// Guardar usuario
	s.users[user.ID] = user
	s.emails[user.Email] = user.ID

	return nil
}

// GetUserByEmail obtiene un usuario por su email
func (s *MemoryStore) GetUserByEmail(email string) (*core.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, exists := s.emails[email]
	if !exists {
		return nil, ErrUserNotFound
	}

	user, exists := s.users[userID]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// GetUserByID obtiene un usuario por su ID
func (s *MemoryStore) GetUserByID(id string) (*core.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// EmailExists verifica si un email ya está registrado
func (s *MemoryStore) EmailExists(email string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.emails[email]
	return exists
}

// GetUserCount retorna el número total de usuarios registrados
func (s *MemoryStore) GetUserCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.users)
}