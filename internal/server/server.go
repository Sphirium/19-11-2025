package server

import (
	"context"
	"net/http"
	"sync"

	"github.com/Sphirium/19-11-2025/internal/handlers"
	"github.com/Sphirium/19-11-2025/internal/storage"
)

type Server struct {
	httpServer *http.Server
	wg         *sync.WaitGroup
}

func NewServer(store *storage.MemoryStore, templatesDir string) *Server {
	wg := &sync.WaitGroup{}

	// создаем обработчики
	checkHandler := handlers.NewCheckHandler(store, wg, templatesDir)
	homeHandler := handlers.NewHomeHandler(templatesDir)

	// создаем сервер
	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: nil,
	}

	// регистрируем маршруты в обработчике ServeMux
	http.HandleFunc("/", homeHandler.Home)
	http.HandleFunc("/check", checkHandler.Check)
	http.HandleFunc("/report", checkHandler.Report)      // POST — для API
	http.HandleFunc("/report-ui", checkHandler.ReportUI) // GET — для браузера

	return &Server{
		httpServer: httpServer,
		wg:         wg,
	}
}

func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	wg := s.wg
	go func() {
		wg.Wait()
	}()
	return s.httpServer.Shutdown(ctx)
}
