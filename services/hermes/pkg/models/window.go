package models

import (
	"fmt"
	"time"

	kafka_models "github.com/dejavu-project/pkg/kafka/models"
)

// WindowKey uniquely identifies a unique time window for aggregation
type WindowKey struct {
	Broker      string
	Symbol      string
	Timeframe   string
	WindowStart int64
}

// String returns a string representation of the WindowKey
func (wk WindowKey) String() string {
	return fmt.Sprintf("%s:%s:%s:%d", wk.Broker, wk.Symbol, wk.Timeframe, wk.WindowStart)
}

// WindowState holds the aggregated data for a specific time window
type WindowState struct {
	candleStick kafka_models.CandleStick // Candlestick data
	LastUpdated time.Time                // When this window was last updated (for expiration)
}
