package rest

import (
	"errors"
	"fmt"
	"link_shortener/internal/transport/rest/middleware"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
)

type Server struct {
	Handlers *Handlers
	Port     string
	logger   *slog.Logger
}

func NewServer(handlers *Handlers, port string, logger *slog.Logger) *Server {
	return &Server{
		Handlers: handlers,
		Port:     port,
		logger:   logger,
	}
}

func (s *Server) StartServer() error {
	router := mux.NewRouter()
	router.Use(middleware.PanicRecovery(s.logger))

	router.Path("/tokens").Methods("POST").HandlerFunc(s.Handlers.HandleCreateToken)
	router.Path("/{shortId}").Methods("GET").HandlerFunc(s.Handlers.HandleOpenLink)

	if err := http.ListenAndServe(fmt.Sprintf(":%s", s.Port), router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}

	return nil
}
