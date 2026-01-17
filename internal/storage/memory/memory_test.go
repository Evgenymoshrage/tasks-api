package memory

import (
	"testing"

	"example.com/tasks-api/internal/models"
)

func TestStorageCRUD(t *testing.T) {
	store := New()

	// Create
	task := models.Task{Title: "Test task"}
	created, err := store.Create(task)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if created.ID == 0 {
		t.Fatal("Expected ID to be assigned")
	}

	// Get
	got, ok := store.Get(created.ID)
	if !ok {
		t.Fatal("Expected to find created task")
	}
	if got.Title != "Test task" {
		t.Errorf("Got title %q, want %q", got.Title, "Test task")
	}

	// Update
	updatedTask := models.Task{Title: "Updated task", Done: true}
	updated, err := store.Update(created.ID, updatedTask)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !updated.Done {
		t.Error("Expected Done = true")
	}

	// List
	tasks := store.List()
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}

	// Delete
	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if _, ok := store.Get(created.ID); ok {
		t.Fatal("Expected task to be deleted")
	}
}
