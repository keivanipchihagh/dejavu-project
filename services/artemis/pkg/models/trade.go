package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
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

	// CreatedAt is the timestamp when this trade record was first created in the system.
	// This field is automatically set when the trade is recorded.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to this trade record.
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTrade creates a new Trade with default values
func NewTrade(side OrderSide, orderType OrderType, quantity float64, price float64, orderID string, commission float64) (*Trade, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}
	if price <= 0 {
		return nil, fmt.Errorf("price must be greater than 0")
	}
	if commission < 0 {
		return nil, fmt.Errorf("commission cannot be negative")
	}
	if orderID == "" {
		return nil, fmt.Errorf("orderID cannot be empty")
	}

	now := time.Now()
	return &Trade{
		ID:         fmt.Sprintf("trade_%s", uuid.NewString()),
		Side:       side,
		Type:       orderType,
		Quantity:   quantity,
		Price:      price,
		Commission: commission,
		Timestamp:  now,
		OrderID:    orderID,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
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
	return t.Side.IsBuy()
}

// IsSell returns true if the trade is a sell
func (t *Trade) IsSell() bool {
	return t.Side.IsSell()
}

// GetPositionSide returns the position side based on the trade side
func (t *Trade) GetPositionSide() PositionSide {
	if t.IsBuy() {
		return PositionSideLong
	}
	return PositionSideShort
}

// GetCommissionPercentage returns the commission as a percentage of trade value
func (t *Trade) GetCommissionPercentage() float64 {
	if t.GetTotalValue() == 0 {
		return 0
	}
	return (t.Commission / t.GetTotalValue()) * 100
}

// String returns a string representation of the trade
func (t *Trade) String() string {
	return fmt.Sprintf("Trade{ID: %s, Side: %v, Quantity: %.8f, Price: %.8f}",
		t.ID, t.Side, t.Quantity, t.Price)
}
