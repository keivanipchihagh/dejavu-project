package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Trade represents a completed trading transaction that results from order execution.
// This struct captures all the details of an actual trade execution, including
// financial metrics, timestamps, and references to related entities like orders
// and positions. Each Trade represents a single fill or partial fill of an Order.
type Trade struct {
	// ID is the unique identifier for this specific trade execution.
	// This field is required and must be a non-empty string.
	// Each trade gets its own unique ID, separate from the order ID.
	ID string `json:"id" validate:"required"`

	// Symbol represents the trading instrument that was traded (e.g., "AAPL", "BTC/USD", "EUR/GBP").
	// This field is required and should match the symbol from the originating order.
	Symbol string `json:"symbol" validate:"required"`

	// Side indicates whether this was a buy or sell trade execution.
	// This field is required and must match the side from the originating order.
	Side OrderSide `json:"side" validate:"required"`

	// Type specifies the order type that generated this trade (e.g., market, limit, stop).
	// This field is required and reflects the type of the originating order.
	Type OrderType `json:"type" validate:"required"`

	// Quantity is the amount that was actually executed in this trade.
	// This field is required and must be greater than 0.
	// For partial fills, this will be less than the original order quantity.
	Quantity float64 `json:"quantity" validate:"required,gt=0"`

	// Price is the actual execution price at which the trade occurred.
	// This field is required and must be greater than 0.
	// This is the market price at the time of execution, which may differ
	// from the order's limit price due to slippage or market conditions.
	Price float64 `json:"price" validate:"required,gt=0"`

	// Commission represents the total trading fees charged for this specific trade.
	// This includes broker fees, exchange fees, and any other transaction costs.
	// Must be greater than or equal to 0.
	Commission float64 `json:"commission" validate:"gte=0"`

	// Timestamp is the exact time when this trade was executed on the exchange.
	// This field is required and represents the actual execution time,
	// which may differ from when the order was placed.
	Timestamp time.Time `json:"timestamp" validate:"required"`

	// OrderID is the unique identifier of the order that generated this trade.
	// This field is required and creates a link between the trade and its originating order.
	// Multiple trades can have the same OrderID if the order was partially filled.
	OrderID string `json:"order_id" validate:"required"`

	// StrategyID is the unique identifier of the trading strategy that created the order.
	// This field is required and allows tracking of trade performance by strategy.
	StrategyID string `json:"strategy_id" validate:"required"`

	// PositionID is the unique identifier of the position this trade affects.
	// This field is optional (omitted from JSON if empty) as some trades
	// may not be associated with a specific position (e.g., day trading).
	PositionID string `json:"position_id,omitempty"`

	// PnL represents the total profit and loss for this trade.
	// This is calculated as (sell_price - buy_price) * quantity - commission.
	// Positive values indicate profit, negative values indicate loss.
	// Can be positive, negative, or zero.
	PnL float64 `json:"pnl"`

	// RealizedPnL is the portion of PnL that has been locked in through this trade.
	// For closing trades, this represents the actual profit/loss realized.
	// For opening trades, this is typically 0 or reflects partial position closes.
	// Can be positive, negative, or zero.
	RealizedPnL float64 `json:"realized_pnl"`

	// UnrealizedPnL is the theoretical profit/loss based on current market prices.
	// This represents the potential gain/loss if the position were closed at current prices.
	// This value changes with market movements and is updated in real-time.
	// Can be positive, negative, or zero.
	UnrealizedPnL float64 `json:"unrealized_pnl"`

	// CreatedAt is the timestamp when this trade record was first created in the system.
	// This field is automatically set when the trade is recorded.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to this trade record.
	// This field is updated when PnL calculations are refreshed or other fields change.
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTrade creates a new Trade with default values
func NewTrade(symbol string, side OrderSide, orderType OrderType, quantity float64, price float64, orderID string, strategyID string) *Trade {
	now := time.Now()
	return &Trade{
		Symbol:     symbol,
		Side:       side,
		Type:       orderType,
		Quantity:   quantity,
		Price:      price,
		Commission: 0,
		Timestamp:  now,
		OrderID:    orderID,
		StrategyID: strategyID,
		PnL:        0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// Validate performs validation on the trade
func (t *Trade) Validate() error {
	if t.ID == "" {
		return errors.New("trade ID is required")
	}

	if t.Symbol == "" {
		return errors.New("symbol is required")
	}

	if !t.Side.IsValid() {
		return errors.New("invalid trade side")
	}

	if !t.Type.IsValid() {
		return errors.New("invalid trade type")
	}

	if t.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	if t.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	if t.Commission < 0 {
		return errors.New("commission cannot be negative")
	}

	if t.OrderID == "" {
		return errors.New("order ID is required")
	}

	if t.StrategyID == "" {
		return errors.New("strategy ID is required")
	}

	return nil
}

// GetTotalValue returns the total value of the trade (quantity * price)
func (t *Trade) GetTotalValue() float64 {
	return t.Quantity * t.Price
}

// GetNetValue returns the net value after commission
func (t *Trade) GetNetValue() float64 {
	return t.GetTotalValue() - t.Commission
}

// IsBuy returns true if the trade is a buy
func (t *Trade) IsBuy() bool {
	return t.Side == OrderSideBuy
}

// IsSell returns true if the trade is a sell
func (t *Trade) IsSell() bool {
	return t.Side == OrderSideSell
}

// CalculatePnL calculates the profit/loss for this trade
func (t *Trade) CalculatePnL(entryPrice float64) {
	if t.IsBuy() {
		// For buy trades, PnL is calculated when selling
		t.UnrealizedPnL = 0
	} else {
		// For sell trades, calculate realized PnL
		t.RealizedPnL = (t.Price-entryPrice)*t.Quantity - t.Commission
		t.PnL = t.RealizedPnL
	}
}

// UpdatePnL updates the PnL values
func (t *Trade) UpdatePnL(realizedPnL, unrealizedPnL float64) {
	t.RealizedPnL = realizedPnL
	t.UnrealizedPnL = unrealizedPnL
	t.PnL = realizedPnL + unrealizedPnL
	t.UpdatedAt = time.Now()
}

// SetPositionID sets the position ID for this trade
func (t *Trade) SetPositionID(positionID string) {
	t.PositionID = positionID
	t.UpdatedAt = time.Now()
}

// MarshalJSON implements json.Marshaler interface
func (t *Trade) MarshalJSON() ([]byte, error) {
	type Alias Trade
	return json.Marshal(&struct {
		*Alias
		Side string `json:"side"`
		Type string `json:"type"`
	}{
		Alias: (*Alias)(t),
		Side:  t.Side.String(),
		Type:  t.Type.String(),
	})
}

// UnmarshalJSON implements json.Unmarshaler interface
func (t *Trade) UnmarshalJSON(data []byte) error {
	type Alias Trade
	aux := &struct {
		*Alias
		Side string `json:"side"`
		Type string `json:"type"`
	}{
		Alias: (*Alias)(t),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Parse side
	side, err := ParseOrderSide(aux.Side)
	if err != nil {
		return fmt.Errorf("invalid side: %w", err)
	}
	t.Side = side

	// Parse type
	orderType, err := ParseOrderType(aux.Type)
	if err != nil {
		return fmt.Errorf("invalid type: %w", err)
	}
	t.Type = orderType

	return nil
}

// String returns a string representation of the trade
func (t *Trade) String() string {
	return fmt.Sprintf("Trade{ID: %s, Symbol: %s, Side: %s, Quantity: %.8f, Price: %.8f, PnL: %.8f}",
		t.ID, t.Symbol, t.Side.String(), t.Quantity, t.Price, t.PnL)
}
