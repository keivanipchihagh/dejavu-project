package service

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dejavu-project/pkg/logger"
)

// Service represents metadata and context for a running service.
// It provides a cancellable context that listens for OS termination signals.
type Service struct {
	Name string          // Name is the identifier for the service
	Ctx  context.Context // Ctx is a context that will be canceled on SIGINT or SIGTERM
}

// ServiceInterface defines the contract for a service lifecycle.
type ServiceInterface interface {
	Start(service *Service)
	Close()
}

// Run initializes logging, handles system signals, and controls the service lifecycle.
func Run(name string, service ServiceInterface) {

	// Configure logging
	logger.SetLogFormat("json")

	// Setup signal handling to capture termination signals
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	service.Start(&Service{
		Name: name,
		Ctx:  ctx,
	})

	// Block until a termination signal is received
	<-ctx.Done()

	// Cleanup resources before exiting
	service.Close()
}
