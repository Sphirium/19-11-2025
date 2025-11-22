package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/Sphirium/19-11-2025/internal/models"
	"github.com/Sphirium/19-11-2025/internal/storage"
)

// findProjectRoot ищет корень проекта по go.mod
func findProjectRoot() (string, error) {
	_, b, _, _ := runtime.Caller(0)
	projectDir := filepath.Dir(filepath.Dir(filepath.Dir(b)))

	for {
		goModPath := filepath.Join(projectDir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return projectDir, nil
		}

		parentDir := filepath.Dir(projectDir)
		if parentDir == projectDir {
			return "", os.ErrNotExist
		}
		projectDir = parentDir
	}
}

func TestCheckHandler_Check(t *testing.T) {
	store := storage.NewMemoryStore()
	wg := &sync.WaitGroup{}

	// Находим корень проекта
	projectRoot, err := findProjectRoot()
	if err != nil {
		t.Fatalf("Не удалось найти корень проекта: %v", err)
	}

	templatesDir := filepath.Join(projectRoot, "templates")
	handler := NewCheckHandler(store, wg, templatesDir)

	// Создаём HTTP-запрос
	body := `{"links": ["https://httpbin.org/status/200", "https://httpbin.org/status/404"]}`
	req := httptest.NewRequest("POST", "/check", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	// Вызываем обработчик
	handler.Check(w, req)

	// Проверяем статус
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Проверяем тело
	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if _, ok := resp["links_num"]; !ok {
		t.Error("Response missing 'links_num'")
	}

	links, ok := resp["links"].(map[string]interface{})
	if !ok {
		t.Error("Response 'links' is not a map")
	}

	if len(links) != 2 {
		t.Errorf("Expected 2 links in response, got %d", len(links))
	}

	// Один должен быть "available", другой — "not available"
	countAvailable := 0
	for _, status := range links {
		if status == "available" {
			countAvailable++
		}
	}

	if countAvailable != 1 {
		t.Errorf("Expected 1 available link, got %d", countAvailable)
	}
}

func TestCheckHandler_Report(t *testing.T) {
	store := storage.NewMemoryStore()
	wg := &sync.WaitGroup{}

	// Находим корень проекта
	projectRoot, err := findProjectRoot()
	if err != nil {
		t.Fatalf("Не удалось найти корень проекта: %v", err)
	}

	templatesDir := filepath.Join(projectRoot, "templates")
	handler := NewCheckHandler(store, wg, templatesDir)

	// Добавим задачу вручную
	task := &models.TaskResult{
		ID:     1,
		Status: "done",
		Links: []models.LinkStatus{
			{URL: "http://example.com", Status: "available", Code: 200},
			{URL: "http://notexist.com", Status: "unavailable", Code: 0},
		},
	}
	store.SetTask(1, task)

	// Создаём HTTP-запрос
	body := `{"links_list": [1]}`
	req := httptest.NewRequest("POST", "/report", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	// Вызываем обработчик
	handler.Report(w, req)

	// Проверяем статус
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
		t.Log("Response body:", w.Body.String())
		return
	}

	// Проверяем Content-Type
	if ct := w.Header().Get("Content-Type"); ct != "text/html" {
		t.Errorf("Expected Content-Type 'text/html', got %s", ct)
		t.Log("Response body:", w.Body.String())
		return
	}

	// Проверяем, что в теле есть HTML-таблица
	respBody := w.Body.String()
	if !strings.Contains(respBody, "<table>") {
		t.Error("Response does not contain HTML table")
	}

	if !strings.Contains(respBody, "example.com") {
		t.Error("Response does not contain example.com")
	}

	if !strings.Contains(respBody, "notexist.com") {
		t.Error("Response does not contain notexist.com")
	}
}

// Тест для checkStatuses (внутренняя функция)
func TestCheckHandler_checkStatuses(t *testing.T) {
	store := storage.NewMemoryStore()
	wg := &sync.WaitGroup{}

	// Находим корень проекта
	projectRoot, err := findProjectRoot()
	if err != nil {
		t.Fatalf("Не удалось найти корень проекта: %v", err)
	}

	templatesDir := filepath.Join(projectRoot, "templates")
	handler := NewCheckHandler(store, wg, templatesDir)

	ctx := context.Background()
	links := []string{"https://httpbin.org/status/200", "https://httpbin.org/status/404"}

	taskID := store.IncrementAndGetID()
	store.SetTask(taskID, &models.TaskResult{ID: taskID, Status: "processing"})

	handler.checkStatuses(taskID, links, ctx)

	task, ok := store.GetTask(taskID)
	if !ok {
		t.Fatal("Task not found after checkStatuses")
	}

	if task.Status != "done" {
		t.Errorf("Expected status 'done', got %s", task.Status)
	}

	if len(task.Links) != 2 {
		t.Errorf("Expected 2 links, got %d", len(task.Links))
	}

	// Проверим, что одна ссылка "available", другая — "unavailable"
	countAvailable := 0
	for _, link := range task.Links {
		if link.Status == "available" {
			countAvailable++
		}
	}

	if countAvailable != 1 {
		t.Errorf("Expected 1 available link, got %d", countAvailable)
	}
}
