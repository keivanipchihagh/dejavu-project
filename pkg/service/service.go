package service

import (
	"github.com/dejavu-project/pkg/log"
)

type Service struct {
	name string
}

type ServiceInterface interface {
	Start(service *Service)
	Close()
}

func Run(name string, service ServiceInterface) {

	// Configure logging
	log.SetLogFormat("json")

	service.Start(&Service{
		name: name,
	})
}
