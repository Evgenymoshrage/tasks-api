package memory

import (
	"errors"
	"sync"
	"time"

	"example.com/tasks-api/internal/models"
	"example.com/tasks-api/internal/storage"
)

type Storage struct {
	mu     sync.Mutex
	tasks  map[int]models.Task
	nextID int
}

func New() *Storage {
	return &Storage{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

func (s *Storage) List() []models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]models.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, t)
	}
	return result
}

func (s *Storage) Create(t models.Task) (models.Task, error) {
	if t.Title == "" {
		return models.Task{}, errors.New("title is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	t.ID = s.nextID
	s.nextID++
	t.CreatedAt = time.Now().Format(time.RFC3339)

	s.tasks[t.ID] = t
	return t, nil
}

func (s *Storage) Get(id int) (models.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tasks[id]
	return t, ok
}

func (s *Storage) Update(id int, t models.Task) (models.Task, error) {
	if t.Title == "" {
		return models.Task{}, errors.New("title is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tasks[id]
	if !ok {
		return models.Task{}, errors.New("not found")
	}

	existing.Title = t.Title
	existing.Done = t.Done
	s.tasks[id] = existing

	return existing, nil
}

func (s *Storage) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return errors.New("not found")
	}
	delete(s.tasks, id)
	return nil
}

// проверка memory.Storage реализует интерфейс
var _ storage.Storage = (*Storage)(nil)
