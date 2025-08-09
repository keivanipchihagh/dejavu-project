package internal

import (
	"time"

	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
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
		kafka.BootstrapServers:     cfg.Kafka.BootstrapServers,
		kafka.SecurityProtocol:     cfg.Kafka.SecurityProtocol,
		kafka.GroupId:              cfg.Kafka.GroupId,
		kafka.StatisticsIntervalMs: cfg.Kafka.StatisticsIntervalMs,
	})
	if err != nil {
		logrus.Fatalf("failed to create producer: %v", err)
	}

	binanceKline := kline.NewBinanceKline("btcusdt")
	klineWebsocket := websocket.NewKlineWebsocket(binanceKline, kafkaPub, "kline_1m")
	go klineWebsocket.Start()

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)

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

	// Close kafka producer
	s.kafkaPub.Close(time.Second * 1)
}
