package internal

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/hermes/internal/aggregator"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/dejavu-project/services/hermes/internal/websocket"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	kafkago "github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
)

type Service struct {
	kafkaPub kafka.Producer
	kafkaSub kafka.Consumer
}

func (s *Service) Start(service *service.Service) {

	// Load all configurations
	cfg, _ := configs.NewConfig[config.Config]()

	// Initialize kafka producer
	kafkaPub := kafka.NewProducer(kafka.ProducerConfig{
		Brokers:      []string{cfg.Kafka.BootstrapServers},
		BatchSize:    100,
		BatchTimeout: 100 * time.Millisecond,
		MaxAttempts:  3,
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		RequiredAcks: kafkago.RequireOne,
		Async:        true,
		AsyncBuffer:  1000,
	})

	// Initialize Kafka consumer
	kafkaSub := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers:           []string{cfg.Kafka.BootstrapServers},
		GroupID:           cfg.Kafka.GroupId,
		MinBytes:          10e3, // 10KB
		MaxBytes:          10e6, // 10MB
		StartOffset:       kafkago.FirstOffset,
		ReadTimeout:       10 * time.Second,
		RetryAttempts:     3,
		RetryDelay:        100 * time.Millisecond,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
		AutoCommit:        true,
		CommitInterval:    1 * time.Second,
	})

	binanceKline := kline.NewBinanceKline("btcusdt")
	klineWebsocket := websocket.NewKlineWebsocket(binanceKline, kafkaPub, "kline_1m")
	go klineWebsocket.Start()

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize Redis client
	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		logrus.Fatalf("failed to create redis client: %v", err)
	}

	stateStore, err := aggregator.NewStateStore(redisClient)
	if err != nil {
		logrus.Fatalf("failed to create state store: %v", err)
	}

	// Initialize repositories
	candleRepo := repositories.NewCandleStickRepo(postgresClient)

	intervals := []models.Interval{
		{Duration: 3 * time.Minute, Name: "kline_3m"},
		{Duration: 5 * time.Minute, Name: "kline_5m"},
		{Duration: 15 * time.Minute, Name: "kline_15m"},
		{Duration: 30 * time.Minute, Name: "kline_30m"},
		{Duration: 1 * time.Hour, Name: "kline_1h"},
		{Duration: 4 * time.Hour, Name: "kline_4h"},
		{Duration: 24 * time.Hour, Name: "kline_1d"},
	}

	aggregator, err := aggregator.NewAggregator(kafkaSub, kafkaPub, candleRepo, stateStore, intervals, "kline_1m", "aggregated_klines")
	if err != nil {
		logrus.Fatalf("failed to create aggregator: %v", err)
	}
	go aggregator.Start()
}

// Shutdown the service
func (s *Service) Close() {
	// Close kafka consumer
	if s.kafkaSub != nil {
		if err := s.kafkaSub.Close(); err != nil {
			logrus.Errorf("failed to close kafka consumer: %v", err)
		}
	}

	// Close kafka producer
	if s.kafkaPub != nil {
		if err := s.kafkaPub.Close(time.Second * 5); err != nil {
			logrus.Errorf("failed to close kafka producer: %v", err)
		}
	}
}
