package userstore

import (
	"sync"
	"uuid"

	"github.com/intamyuto/http-service/internal/domain"
)

type Store struct {
	mu    sync.RWMutex
	users map[string]domain.User
}

func New() *Store {
	return &Store{users: make(map[string]domain.User)}
}

func (s *Store) Get() []domain.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]domain.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

func (s *Store) GetById(id string) (domain.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	return user, ok
}

func (s *Store) Create(name string, age int) domain.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := domain.User{ID: uuid.NewV7().String(), Name: name, Age: age}
	s.users[user.ID] = user
	return user
}

func (s *Store) Update(user domain.User) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[user.ID]; !ok {
		return false
	}
	s.users[user.ID] = user
	return true
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return false
	}
	delete(s.users, id)
	return true
}
