package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/apollo/internal/config"
	"github.com/dejavu-project/services/apollo/internal/handler"
	"github.com/sirupsen/logrus"
)

type Service struct {
	server *http.Server
	ctx    context.Context
}

func (s *Service) Start(service *service.Service) {
	// Load configuration
	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("failed to load service config: %v", err)
	}

	s.ctx = service.Ctx

	handler := handler.NewHandler()
	Addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	logrus.WithFields(logrus.Fields{
		"host": cfg.Server.Host,
		"port": cfg.Server.Port,
		"addr": Addr,
	}).Info("Starting HTTP server")

	s.server = &http.Server{
		Addr:    Addr,
		Handler: handler.Mux,
	}
	err = s.server.ListenAndServe() // Start the server
	if err != nil {
		logrus.Fatalf("failed to start server: %v", err)
	}
}

func (s *Service) Close() {
	if err := s.server.Shutdown(s.ctx); err != nil {
		logrus.WithError(err).Error("failed to shutdown server")
	}
}
