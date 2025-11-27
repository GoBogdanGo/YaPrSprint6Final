package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	httpServer *http.Server
	logger     *log.Logger
}

func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()

	// базловая страница
	mux.HandleFunc("/", handlers.Index)
	// загрузка файла
	mux.HandleFunc("/upload", handlers.Upload)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		httpServer: srv,
		logger:     logger,
	}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}
