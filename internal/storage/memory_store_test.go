package storage

import (
	"testing"

	"github.com/Sphirium/19-11-2025/internal/models"
)

func TestMemoryStore(t *testing.T) {
	store := NewMemoryStore()

	// Тест: IncrementAndGetID
	id1 := store.IncrementAndGetID()
	id2 := store.IncrementAndGetID()

	if id1 != 0 || id2 != 1 {
		t.Errorf("Expected IDs 0 and 1, got %d and %d", id1, id2)
	}

	// Тест: SetTask и GetTask
	task := &models.TaskResult{
		ID:     100,
		Status: "done",
		Links:  []models.LinkStatus{{URL: "http://example.com", Status: "available", Code: 200}},
	}

	store.SetTask(100, task)

	got, ok := store.GetTask(100)
	if !ok {
		t.Fatal("Task not found")
	}

	if got.Status != "done" {
		t.Errorf("Expected status 'done', got %s", got.Status)
	}

	if len(got.Links) != 1 {
		t.Errorf("Expected 1 link, got %d", len(got.Links))
	}

	if got.Links[0].URL != "http://example.com" {
		t.Errorf("Expected URL 'http://example.com', got %s", got.Links[0].URL)
	}
}
