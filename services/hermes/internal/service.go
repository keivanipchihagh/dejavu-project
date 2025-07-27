package internal

import (
	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/hermes/internal/brokers"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/ingest"
	"github.com/dejavu-project/services/hermes/internal/streamline"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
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
		kafka.BootstrapServers: cfg.Kafka.BootstrapServers,
		kafka.SecurityProtocol: cfg.Kafka.SecurityProtocol,
	})
	if err != nil {
		logrus.Fatal(err)
	}

	// Initialize Kafka consumer
	kafkaSub, err := kafka.NewConsumer(kafka1.ConfigMap{
		kafka.BootstrapServers: cfg.Kafka.BootstrapServers,
		kafka.SecurityProtocol: cfg.Kafka.SecurityProtocol,
	})
	if err != nil {
		logrus.Fatal("failed to create producer: %v", err)
	}

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)

	// Initialize Redis client
	redisClient := redis.NewRedisClient(configs.RedisConfig{})
	stateStore := streamline.NewRedisStateStore(redisClient)

	// Initialize repositories
	candleRepo := repositories.NewCandleStickRepo(postgresClient)

	streamline := streamline.NewStreamLine(kafkaPub, kafkaSub, candleRepo, stateStore, "1m", "5m", 1)

	broker := brokers.NewBinanceSymbol("btcusdt", "1m")
	socket := ingest.NewWebSocketManager(broker, kafkaPub)
	socket.Start()
}

// Shutdown the service
func (s *Service) Close() {
	s.kafkaPub.Close()
}
