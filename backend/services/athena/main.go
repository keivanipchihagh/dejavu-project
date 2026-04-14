package main

import (
	_ "go.uber.org/automaxprocs"

	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/athena/internal"
)

func main() {
	service.Run("athena", &internal.Service{})
}
