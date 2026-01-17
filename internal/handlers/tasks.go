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

/* ==================== /tasks (GET, POST) ==================== */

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

/* ====================   /tasks/{id} (GET, PUT, DELETE) ==================== */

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
