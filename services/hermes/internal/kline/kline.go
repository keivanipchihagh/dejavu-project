package kline

import (
	"context"
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/gorilla/websocket"
)

type Kline interface {
	Connect(ctx context.Context) (*websocket.Conn, error)
	ParseMessage(msg []byte) (*models.CandleStick, error)
	KeepAliveRoutine(ctx context.Context, duration time.Duration)
	GetName() string
}
