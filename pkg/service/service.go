package service

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/prometheus"
)

// Service represents metadata and context for a running service.
// It provides a cancellable context that listens for OS termination signals.
type Service struct {
	Name       string
	Ctx        context.Context
	Metrics    *prometheus.Metrics
	Config     *configs.Config
	Prometheus *prometheus.Prometheus
}

// ServiceInterface defines the contract for a service lifecycle.
type ServiceInterface interface {
	Start(service *Service)
	Close()
}

// Run initializes logging, handles system signals, and controls the service lifecycle.
func Run(name string, service ServiceInterface) {

	// Setup signal handling to capture termination signals
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Load base configurations
	config, err := configs.NewBaseConfigs()
	if err != nil {
		panic(err)
	}

	// Configure logger
	logger.SetLogFormat(config.Logger.Format)
	logger.SetLogLevel(config.Logger.Level)

	// Run Prometheus server
	pm := prometheus.NewPrometheus(config.Prometheus.Port)
	go pm.RunHTTPServer()

	service.Start(&Service{
		Name:       name,
		Ctx:        ctx,
		Config:     config,
		Prometheus: pm,
	})

	// Block until a termination signal is received
	<-ctx.Done()

	// Cleanup resources before exiting
	service.Close()
}
