package service

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dejavu-project/pkg/prometheus"
	"github.com/sirupsen/logrus"
)

// Service contains metadata, configuration, and runtime context
// for a running service instance. It also includes optional
// references to supporting components like Prometheus metrics.
type Service struct {
	Name       string
	Ctx        context.Context
	Metrics    *prometheus.Metrics
	Prometheus *prometheus.Prometheus
}

// ServiceInterface defines the lifecycle methods for a service.
// Implementations should handle startup logic in Start()
// and perform cleanup in Close().
type ServiceInterface interface {
	Start(service *Service)
	Close()
}

// Run initializes logging, handles system signals, and controls the service lifecycle.
func Run(name string, service ServiceInterface) {

	// Create a context that is cancelled on interrupt or SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run Prometheus server
	pm := prometheus.NewPrometheus(9090)
	go pm.RunHTTPServer()

	logrus.WithFields(logrus.Fields{
		"service": name,
		"pid":     os.Getpid(),
	}).Info("Starting service")

	// Build and start the service
	go service.Start(&Service{
		Name:       name,
		Ctx:        ctx,
		Prometheus: pm,
	})

	// Wait for termination signal
	<-ctx.Done()
	logrus.Info("Termination signal received, shutting down...")

	// Clean up before exit
	service.Close()
}
