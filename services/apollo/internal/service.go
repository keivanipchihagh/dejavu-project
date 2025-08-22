package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/apollo/internal/config"
	"github.com/dejavu-project/services/apollo/internal/handler"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	artemisRepo "github.com/dejavu-project/services/artemis/pkg/repositories"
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

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, service.Config.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(service.Name, postgresClient)
	backtestRepo := artemisRepo.NewBacktestRepository(service.Name, postgresClient)

	s.ctx = service.Ctx

	handler := handler.NewHandler(userRepo, backtestRepo)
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
