package kline

import (
	"context"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type klineStr struct {
	Symbols []string
	Conn    *websocket.Conn
	Logger  *logrus.Entry
	Ctx     context.Context
	Cancel  context.CancelFunc
	Name    string
}

type Kline interface {
	Connect() (*websocket.Conn, error)
	ParseMessage(msg []byte) (*models.CandleStick, error)
	keepAliveRoutine(duration time.Duration)
	GetName() string
	subscribeToSymbols() error
	Close()
}

// Close closes the WebSocket connection and cancels the context
func (k *klineStr) Close() {
	k.Cancel()
	if k.Conn != nil {
		k.Conn.Close()
	}
}

// GetName returns the name of the kline broker
func (k *klineStr) GetName() string {
	return k.Name
}
