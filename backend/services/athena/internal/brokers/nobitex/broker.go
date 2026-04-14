package nobitex

import (
	"github.com/dejavu-project/services/athena/internal/brokers"
)

// Ensure NobitexBroker implements the Broker interface at compile time.
var _ brokers.Broker = (*NobitexBroker)(nil)
