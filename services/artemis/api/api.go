package api

import (
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/sirupsen/logrus"
)

type Server struct {
	pb.UnimplementedArtemisServiceServer
	handler *handlers.Handler
	logger  *logrus.Entry
}

var PublicPaths = []string{}

// NewServer creates a new handler
func NewServer(handler *handlers.Handler) *Server {
	return &Server{
		handler: handler,
		logger:  logrus.WithField("module", "server"),
	}
}
