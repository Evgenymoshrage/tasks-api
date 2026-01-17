tasks-api/
  cmd/server/main.go
  internal/handlers/tasks.go        // TODO: реализовать логику
  internal/handlers/errors.go
  internal/handlers/health.go
  internal/handlers/helpers.go
  internal/models/task.go           // модель данных
  internal/storage/storage.go       // интерфейс Storage
  internal/storage/memory/memory.go  // реализация
  internal/http/middleware.go       // middleware

package main

import (
	"log"
	"net/http"

	"example.com/tasks-api/internal/handlers"
	httpmiddleware "example.com/tasks-api/internal/http"
	"example.com/tasks-api/internal/storage/memory"
)

func main() {
	// 1. Создаём потокобезопасное хранилище
	store := memory.New()

	// 2. Создаём обработчики с доступом к хранилищу
	h := handlers.New(store)

	// 3. Создаём роутер
	mux := http.NewServeMux()

	// Эндпоинт коллекции /tasks
	mux.HandleFunc("/tasks", h.TasksCollection) // поддерживает GET и POST

	// Эндпоинт конкретного элемента /tasks/{id}
	mux.HandleFunc("/tasks/", h.TaskItem) // поддерживает GET, PUT, DELETE

	// Эндпоинт проверки состояния сервера /health
	mux.HandleFunc("/health", handlers.Health) // GET

	// 4. Оборачиваем роутер middleware для логирования
	loggedMux := httpmiddleware.Logging(mux)

	// 5. Запуск сервера
	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", loggedMux); err != nil {
		log.Fatal(err)
	}
}


tasks.go
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"example.com/tasks-api/internal/models"
	"example.com/tasks-api/internal/storage"
)

type Handler struct { // хранит ссылку на хранилище
	Store storage.Storage
}

func New(s storage.Storage) *Handler { // создаёт новый Handler с указанным хранилищем
	return &Handler{Store: s}
}

/*
====================
/tasks (GET, POST)
====================
*/

func (h *Handler) TasksCollection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context() // получаем контекст запроса для обработки отмены/таймаута

	switch r.Method {
	case http.MethodGet:
		// Асинхронно получаем список задач
		done := make(chan []models.Task, 1)
		go func() {
			tasks := h.Store.List()
			done <- tasks
		}()

		select {
		case <-ctx.Done(): // Если клиент отменил запрос или произошёл таймаут, прерываем операцию
			WriteError(w, http.StatusRequestTimeout, "request_cancelled", "client closed connection or timeout")
			return
		case tasks := <-done:
			WriteJSON(w, http.StatusOK, tasks)
		}

	case http.MethodPost:
		var t models.Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON")
			return
		}
		defer r.Body.Close()

		// Асинхронно создаём задачу
		done := make(chan struct {
			task models.Task
			err  error
		}, 1)

		go func() {
			created, err := h.Store.Create(t)
			done <- struct {
				task models.Task
				err  error
			}{created, err}
		}()

		select {
		case <-ctx.Done():
			WriteError(w, http.StatusRequestTimeout, "request_cancelled", "client closed connection or timeout")
			return
		case result := <-done:
			if result.err != nil {
				WriteError(w, http.StatusBadRequest, "validation_error", result.err.Error())
				return
			}
			WriteJSON(w, http.StatusCreated, result.task)
		}

	default:
		WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (h *Handler) TaskItem(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	ctx := r.Context() // контекст запроса

	switch r.Method {

	case http.MethodGet:
		done := make(chan struct {
			task models.Task
			ok   bool
		}, 1)

		go func() {
			t, ok := h.Store.Get(id)
			done <- struct {
				task models.Task
				ok   bool
			}{t, ok}
		}()

		select {
		case <-ctx.Done():
			WriteError(w, http.StatusRequestTimeout, "request_cancelled", "client closed connection or timeout")
			return
		case result := <-done:
			if !result.ok {
				WriteError(w, http.StatusNotFound, "not_found", "task not found")
				return
			}
			WriteJSON(w, http.StatusOK, result.task)
		}

	case http.MethodPut:
		var t models.Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON")
			return
		}
		defer r.Body.Close()

		done := make(chan struct {
			task models.Task
			err  error
		}, 1)

		go func() {
			updated, err := h.Store.Update(id, t)
			done <- struct {
				task models.Task
				err  error
			}{updated, err}
		}()

		select {
		case <-ctx.Done():
			WriteError(w, http.StatusRequestTimeout, "request_cancelled", "client closed connection or timeout")
			return
		case result := <-done:
			if result.err != nil {
				if result.err.Error() == "not found" {
					WriteError(w, http.StatusNotFound, "not_found", "task not found")
				} else {
					WriteError(w, http.StatusBadRequest, "validation_error", result.err.Error())
				}
				return
			}
			WriteJSON(w, http.StatusOK, result.task)
		}

	case http.MethodDelete:
		done := make(chan error, 1)

		go func() {
			done <- h.Store.Delete(id)
		}()

		select {
		case <-ctx.Done():
			WriteError(w, http.StatusRequestTimeout, "request_cancelled", "client closed connection or timeout")
			return
		case err := <-done:
			if err != nil {
				WriteError(w, http.StatusNotFound, "not_found", "task not found")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}

	default:
		WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}


errors.go
package handlers

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}


task.go
package models

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"created_at,omitempty"`
}

health.go
package handlers

import (
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

helpers.go
package handlers

import (
	"encoding/json"
	"net/http"
)

// WriteJSON сериализует структуру в JSON и отправляет клиенту
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError отправляет единый формат ошибок в JSON
func WriteError(w http.ResponseWriter, status int, code, msg string) {
	WriteJSON(w, status, ErrorResponse{
		Error: APIError{
			Code:    code,
			Message: msg,
		},
	})
}


storage.go
package storage

import "tasks-api/internal/models"

type Storage interface {
	List() []models.Task
	Create(models.Task) (models.Task, error)
	Get(id int) (models.Task, bool)
	Update(id int, models.Task) (models.Task, error)
	Delete(id int) error
}




memory.go
package memory

import (
	"errors"
	"sync"
	"time"

	"tasks-api/internal/models"
	"tasks-api/internal/storage"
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



middleware.go  
package httpmiddleware

import (
	"log"
	"net/http"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}