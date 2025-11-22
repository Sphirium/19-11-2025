package handlers

import (
	"context"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/Sphirium/19-11-2025/internal/models"
	"github.com/Sphirium/19-11-2025/internal/storage"
)

type CheckHandler struct {
	store        *storage.MemoryStore
	wg           *sync.WaitGroup
	templatePath string
}

func NewCheckHandler(store *storage.MemoryStore, wg *sync.WaitGroup, templatesDir string) *CheckHandler {
	return &CheckHandler{
		store:        store,
		wg:           wg,
		templatePath: filepath.Join(templatesDir, "report.html"),
	}
}

// Check обрабатывает POST-запросы на проверку ссылок
func (h *CheckHandler) Check(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Links []string `json:"links"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	taskID := h.store.IncrementAndGetID()

	h.store.SetTask(taskID, &models.TaskResult{ID: taskID, Status: "processing"})

	h.wg.Add(1)

	go func() {
		defer h.wg.Done()
		h.checkStatuses(taskID, req.Links, r.Context())
	}()

	// Ждем, пока задача не будет завершена, чтобы получить статусы
	for {
		task, ok := h.store.GetTask(taskID)
		if ok && task.Status == "done" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Формируем ответ как {"links": {"url": "status", ...}, "links_num": ID}
	task, _ := h.store.GetTask(taskID)
	respLinks := make(map[string]string)
	for _, ls := range task.Links {
		status := "not available"
		if ls.Status == "available" {
			status = "available"
		}
		respLinks[ls.URL] = status
	}

	resp := map[string]interface{}{
		"links":     respLinks,
		"links_num": taskID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// checkStatuses проверяет статусы ссылок и обновляет результат
func (h *CheckHandler) checkStatuses(taskID int, links []string, ctx context.Context) {
	statuses := make([]models.LinkStatus, len(links))

	client := &http.Client{Timeout: 10 * time.Second}

	for i, link := range links {
		select {
		case <-ctx.Done():
			statuses[i] = models.LinkStatus{URL: link, Status: "unavailable", Code: 0}
			continue
		default:
		}

		resp, err := client.Get(link)
		if err != nil {
			statuses[i] = models.LinkStatus{URL: link, Status: "unavailable", Code: 0}
		} else {
			resp.Body.Close()
			status := "unavailable"
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				status = "available"
			}
			statuses[i] = models.LinkStatus{URL: link, Status: status, Code: resp.StatusCode}
		}
	}

	if task, ok := h.store.GetTask(taskID); ok {
		task.Links = statuses
		task.Status = "done"
		h.store.SetTask(taskID, task)
	}
}

// Report обрабатывает POST-запросы на генерацию отчета
func (h *CheckHandler) Report(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		LinksList []int `json:"links_list"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var allLinks []models.LinkStatus

	for _, id := range req.LinksList {
		if result, ok := h.store.GetTask(id); ok {
			if result.Status == "done" {
				allLinks = append(allLinks, result.Links...)
			}
		}
	}

	tmpl, err := template.ParseFiles(h.templatePath)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, allLinks)
}

// ReportUI обрабатывает GET /report-ui — для просмотра в браузере
func (h *CheckHandler) ReportUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем ID из query-параметра ?links_num=1
	linksNumStr := r.URL.Query().Get("links_num")
	if linksNumStr == "" {
		http.Error(w, "Missing ?links_num=1", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(linksNumStr)
	if err != nil {
		http.Error(w, "Invalid links_num", http.StatusBadRequest)
		return
	}

	// Получаем задачу
	task, ok := h.store.GetTask(id)
	if !ok || task.Status != "done" {
		http.Error(w, "Task not found or still processing", http.StatusNotFound)
		return
	}

	// Рендерим HTML-шаблон
	tmpl, err := template.ParseFiles(h.templatePath)
	if err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, task.Links)
}
