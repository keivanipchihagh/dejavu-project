package main

import (
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/internal"
)

func main() {
	service.Run("artemis", &internal.Service{})
}
