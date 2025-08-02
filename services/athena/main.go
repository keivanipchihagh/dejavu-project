package main

import (
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/athena/internal"
)

func main() {
	service.Run("athena", &internal.Service{})
}
