package internal

import (
	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/hermes/internal/brokers"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/ingest"
	"github.com/sirupsen/logrus"
)

type Service struct {
	kafkaPub kafka.Producer
}

func (s *Service) Start(service *service.Service) {

	// Load all configurations
	cfg, _ := configs.NewConfig[config.Config]()

	// Initialzie kafka producer
	kafkaPub, err := kafka.NewProducer(kafka1.ConfigMap{
		// kafka.LingerMs:         cfg.Kafka.LingerMS,
		// kafka.BatchSize:        cfg.Kafka.BatchSize,
		kafka.BootstrapServers: cfg.Kafka.BootstrapServers,
		kafka.SecurityProtocol: cfg.Kafka.SecurityProtocol,
		// kafka.QueueBufferingMaxMessages: cfg.Kafka.QueueBufMaxMsg,
		// kafka.QueueBufferingMaxKbytes:   cfg.Kafka.QueueBufMaxKbytes,
		// kafka.QueueBufferingMaxMs:       cfg.Kafka.QueueBufMaxMs,
	})
	if err != nil {
		logrus.Fatal(err)
	}

	broker := brokers.NewBinanceSymbol("btcusdt", "1m")
	socket := ingest.NewWebSocketManager(broker, kafkaPub)
	socket.Start()

	select {}
}

// Shutdown the service
func (s *Service) Close() {
	s.kafkaPub.Close()
}
