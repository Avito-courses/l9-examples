package storage

import (
	"sync"

	"github.com/l9/pizzeria/internal/model"
)

type Storage interface {
	Create(pizza *model.Pizza) *model.Pizza
	Get(id int) (*model.Pizza, bool)
}

type MemoryStorage struct {
	mu     sync.RWMutex
	pizzas map[int]*model.Pizza
	nextID int
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		pizzas: make(map[int]*model.Pizza),
		nextID: 1,
	}
}

func (s *MemoryStorage) Create(pizza *model.Pizza) *model.Pizza {
	s.mu.Lock()
	defer s.mu.Unlock()

	pizza.ID = s.nextID
	s.nextID++
	s.pizzas[pizza.ID] = pizza
	return pizza
}

func (s *MemoryStorage) Get(id int) (*model.Pizza, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pizza, exists := s.pizzas[id]
	return pizza, exists
}
