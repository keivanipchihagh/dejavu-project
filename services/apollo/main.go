package main

import (
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/apollo/internal"
)

func main() {
	service.Run("apollo", &internal.Service{})
}
