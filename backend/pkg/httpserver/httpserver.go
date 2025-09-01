package httpserver

import (
	"context"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"
)

type Config struct {
	Port string `default:"8081" envconfig:"HTTP_PORT"`
}

type Server struct {
	config Config
	server *http.Server
}

func New(handler http.Handler, c Config) *Server {
	return &Server{
		config: c,
		server: &http.Server{
			Addr:         ":" + c.Port,
			Handler:      handler,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func (s *Server) Run() error {
	log.Warnf("HTTP server starting on :%s", s.config.Port)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Info("shutting down HTTP server...")
	return s.server.Shutdown(ctx)
}
