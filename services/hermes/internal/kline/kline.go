package kline

import (
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/gorilla/websocket"
)

type Kline interface {
	Connect() (*websocket.Conn, error)
	ParseMessage(msg []byte) (*models.CandleStick, error)
	keepAliveRoutine(duration time.Duration)
	GetName() string
	subscribeToSymbols() error
	Close()
}
