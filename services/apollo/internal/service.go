package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dejavu-project/pkg/logger"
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

	// Configure logging
	logger.SetLogFormat(cfg.Logger.Format)
	logger.SetLogLevel(cfg.Logger.Level)

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(service.Name, postgresClient)
	backtestRepo := artemisRepo.NewBacktestRepo(service.Name, postgresClient)
	symbolRepo := repositories.NewSymbolRepo(service.Name, postgresClient)
	brokerRepo := repositories.NewBrokerRepo(service.Name, postgresClient)

	s.ctx = service.Ctx

	// Initialize handler
	handler := handler.NewHandler(userRepo, backtestRepo, symbolRepo, brokerRepo)
	Addr := fmt.Sprintf("%s:%d", cfg.HttpServer.Host, cfg.HttpServer.Port)
	logrus.WithFields(logrus.Fields{
		"host": cfg.HttpServer.Host,
		"port": cfg.HttpServer.Port,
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
