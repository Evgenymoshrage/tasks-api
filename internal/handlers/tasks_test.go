package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"example.com/tasks-api/internal/handlers"
	"example.com/tasks-api/internal/models"
	"example.com/tasks-api/internal/storage/memory"
)

func TestTasksCollectionHandlers(t *testing.T) {
	store := memory.New()
	h := handlers.New(store)

	t.Run("POST /tasks", func(t *testing.T) {
		taskJSON := `{"title":"Test Task"}`
		req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(taskJSON))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		h.TasksCollection(w, req)
		resp := w.Result()

		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("Expected status 201, got %d", resp.StatusCode)
		}

		var created models.Task
		if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if created.ID == 0 || created.Title != "Test Task" {
			t.Fatalf("Unexpected task returned: %+v", created)
		}
	})

	t.Run("GET /tasks", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
		w := httptest.NewRecorder()

		h.TasksCollection(w, req)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		var tasks []models.Task
		if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if len(tasks) != 1 {
			t.Fatalf("Expected 1 task, got %d", len(tasks))
		}
	})
}

func TestTaskItemHandlers(t *testing.T) {
	store := memory.New()
	h := handlers.New(store)

	// создаём задачу, чтобы использовать её ID
	created, _ := store.Create(models.Task{Title: "Item Test"})

	t.Run("GET /tasks/{id}", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/tasks/"+strconv.Itoa(created.ID), nil)
		w := httptest.NewRecorder()

		h.TaskItem(w, req)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		var task models.Task
		if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if task.ID != created.ID {
			t.Fatalf("Expected task ID %d, got %d", created.ID, task.ID)
		}
	})

	t.Run("PUT /tasks/{id}", func(t *testing.T) {
		updateJSON := `{"title":"Updated Task","done":true}`
		req := httptest.NewRequest(http.MethodPut, "/tasks/"+strconv.Itoa(created.ID), bytes.NewBufferString(updateJSON))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		h.TaskItem(w, req)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", resp.StatusCode)
		}

		var updated models.Task
		if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if updated.Title != "Updated Task" || !updated.Done {
			t.Fatalf("Task not updated correctly: %+v", updated)
		}
	})

	t.Run("DELETE /tasks/{id}", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/tasks/"+strconv.Itoa(created.ID), nil)
		w := httptest.NewRecorder()

		h.TaskItem(w, req)
		resp := w.Result()

		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("Expected status 204, got %d", resp.StatusCode)
		}

		// проверяем, что задача удалена
		_, ok := store.Get(created.ID)
		if ok {
			t.Fatalf("Task was not deleted")
		}
	})
}
