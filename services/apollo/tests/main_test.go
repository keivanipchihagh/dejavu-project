package tests

import (
	"os"
	"testing"
)

var service *TestService

func TestMain(m *testing.M) {
	service = &TestService{}
	service.Start()
	defer service.Close()
	os.Exit(m.Run())
}
