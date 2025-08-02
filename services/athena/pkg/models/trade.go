package models

import (
	"errors"
	"time"
	"encoding/json"
	"fmt"
)

// Trade represents a completed trade with all its associated metadata
type Trade struct {
	ID                string      `json:"id" validate:"required"`
	Symbol            string      `json:"symbol" validate:"required"`
	Side              OrderSide   `json:"side" validate:"required"`
	Type              OrderType   `json:"type" validate:"required"`
	Quantity          float64     `json:"quantity" validate:"required,gt=0"`
	Price             float64     `json:"price" validate:"required,gt=0"`
	Commission        float64     `json:"commission" validate:"gte=0"`
	Timestamp         time.Time   `json:"timestamp" validate:"required"`
	OrderID           string      `json:"order_id" validate:"required"`
	StrategyID        string      `json:"strategy_id" validate:"required"`
	PositionID        string      `json:"position_id,omitempty"`
	PnL               float64     `json:"pnl"`
	RealizedPnL       float64     `json:"realized_pnl"`
	UnrealizedPnL     float64     `json:"unrealized_pnl"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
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
		t.RealizedPnL = (t.Price - entryPrice) * t.Quantity - t.Commission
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
