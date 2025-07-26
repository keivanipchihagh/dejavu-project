package main

import (
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/hermes/internal"
)

func main() {
	service.Run("hermes", &internal.Service{})
}
