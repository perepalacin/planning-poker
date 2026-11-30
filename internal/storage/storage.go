package storage

import "sync"

type Storage[T any] struct {
	table map[string]T
	mu    sync.Mutex
}

func NewStorage[T any]() *Storage[T] {
	return &Storage[T]{table: make(map[string]T)}
}

func (s *Storage[T]) FindAll() ([]T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.table) == 0 {
		return []T{}, false
	}

	items := make([]T, 0, len(s.table))
	for _, value := range s.table {
		items = append(items, value)
	}

	return items, true
}

func (s *Storage[T]) Save(id string, item T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.table[id] = item
}

func (s *Storage[T]) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.table, id)
}

func (s *Storage[T]) FindById(id string) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	value, ok := s.table[id]
	return value, ok
}
