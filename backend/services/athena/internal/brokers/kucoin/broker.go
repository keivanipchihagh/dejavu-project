package kucoin

import (
	"github.com/dejavu-project/services/athena/internal/brokers"
)

// Ensure KuCoinBroker implements the Broker interface at compile time.
var _ brokers.Broker = (*KuCoinBroker)(nil)
