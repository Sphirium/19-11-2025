package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
)

// HomeHandler обрабатывает главную страницу
type HomeHandler struct {
	templatePath string
}

func NewHomeHandler(templatesDir string) *HomeHandler { // определяем местоположение home.html
	return &HomeHandler{
		templatePath: filepath.Join(templatesDir, "home.html"),
	}
}

func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) { // метод Home принимает только GET-запросы
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles(h.templatePath) // читаем файл и парсим данные
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, nil) // рендерим шаблон
}
