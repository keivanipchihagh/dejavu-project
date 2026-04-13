package main

import (
	_ "go.uber.org/automaxprocs"

	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/internal"
)

func main() {
	service.Run("artemis", &internal.Service{})
}
