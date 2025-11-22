package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/Sphirium/19-11-2025/internal/server"
	"github.com/Sphirium/19-11-2025/internal/storage"
)

// findProjectRoot ищет корень проекта по go.mod
func findProjectRoot() (string, error) {
	_, b, _, _ := runtime.Caller(0)
	projectDir := filepath.Dir(filepath.Dir(b))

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

func main() {
	store := storage.NewMemoryStore() // инициализируем хранилище задач в памяти

	projectRoot, err := findProjectRoot() // находим корень проекта, чтобы определить место go.mod
	if err != nil {
		log.Fatalf("Не удалось найти корень проекта: %v", err)
	}

	templatesDir := filepath.Join(projectRoot, "templates") // находим папку templates, чтобы отрендерить страницу HTML

	server := server.NewServer(store, templatesDir) // инициализируем сервер с его конфигом

	go func() { // асинхронно запускаем сервер
		log.Println("Server starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// канал stop принимает сигнал ОС
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM) // получаем и записываем сигнал в канала stop

	<-stop
	log.Println("Shutdown signal received")

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil { // корректно завершаем работу сервера
		log.Fatalf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped gracefully")
}
