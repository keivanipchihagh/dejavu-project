package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Trade represents a completed trading transaction that results from order execution.
// This struct captures all the details of an actual trade execution, including
// financial metrics, timestamps, and references to related entities like orders
// and positions. Each Trade represents a single fill or partial fill of an Order.
//
// Trade Lifecycle:
// 1. Created when an order is executed (fully or partially)
// 2. Contains execution details: price, quantity, commission, timestamp
// 3. Links back to the originating order via OrderID
// 4. Used for P&L calculations, position tracking, and audit trails
type Trade struct {
	// ID is the unique identifier for this specific trade execution.
	// Each trade gets its own unique ID, separate from the order ID.
	// Format: "trade_" + UUID string
	// Used for database storage, audit trails, and trade reconciliation.
	ID string `json:"id" validate:"required"`

	// Side indicates whether this was a buy or sell trade execution.
	// This field is required and must match the side from the originating order.
	// Determines the direction of the trade and affects P&L calculations.
	// Buy trades increase position size; sell trades decrease it.
	Side OrderSide `json:"side" validate:"required"`

	// Type specifies the order type that generated this trade (e.g., market, limit, stop).
	// This field is required and reflects the type of the originating order.
	// Affects execution quality, slippage analysis, and trading strategy evaluation.
	// Market orders typically have higher slippage but guaranteed execution.
	Type OrderType `json:"type" validate:"required"`

	// Quantity is the amount that was actually executed in this trade.
	// This field is required and must be greater than 0.
	// For partial fills, this will be less than the original order quantity.
	// Represents the actual number of units traded, not the requested amount.
	// Used for position calculations and trade volume analysis.
	Quantity decimal.Decimal `json:"quantity" validate:"required,gt=0"`

	// Price is the actual execution price at which the trade occurred.
	// This field is required and must be greater than 0.
	// This is the market price at the time of execution, which may differ
	// from the order's limit price due to slippage or market conditions.
	// Used for P&L calculations, average price computations, and market analysis.
	Price decimal.Decimal `json:"price" validate:"required,gt=0"`

	// Commission represents the total trading fees charged for this specific trade.
	// This includes broker fees, exchange fees, and any other transaction costs.
	// Affects net P&L calculations and trading cost analysis.
	// Typically calculated as a percentage of trade value or fixed fee per trade.
	Commission decimal.Decimal `json:"commission" validate:"gte=0"`

	// Timestamp is the exact time when this trade was executed on the exchange.
	// This field is required and represents the actual execution time,
	// which may differ from when the order was placed.
	// Used for trade timing analysis, latency measurements, and audit trails.
	// Stored in UTC to ensure consistency across time zones.
	Timestamp time.Time `json:"timestamp" validate:"required"`

	// OrderID is the unique identifier of the order that generated this trade.
	// This field is required and creates a link between the trade and its originating order.
	// Multiple trades can have the same OrderID if the order was partially filled.
	// Used for order-trade reconciliation and audit trails.
	OrderID string `json:"order_id" validate:"required"`

	// CreatedAt is the timestamp when this trade record was first created in the system.
	// This field is automatically set when the trade is recorded.
	// Used for system audit trails and data integrity verification.
	// Differs from Timestamp which represents actual market execution time.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to this trade record.
	// Updated whenever trade data is modified (e.g., commission adjustments).
	// Used for data synchronization and change tracking.
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTrade creates a new Trade with default values and validation.
// This constructor ensures all required fields are properly initialized
// and validates the input parameters according to business rules.
func NewTrade(side OrderSide, orderType OrderType, quantity decimal.Decimal, price decimal.Decimal, orderID string, commission decimal.Decimal) (*Trade, error) {
	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("price must be greater than 0")
	}
	if orderID == "" {
		return nil, fmt.Errorf("order ID cannot be empty")
	}
	if commission.LessThan(decimal.Zero) {
		return nil, fmt.Errorf("commission cannot be negative")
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
func (t *Trade) GetTotalValue() decimal.Decimal {
	return t.Quantity.Mul(t.Price)
}

// GetNetValue returns the net value of the trade after commission
func (t *Trade) GetNetValue() decimal.Decimal {
	return t.GetTotalValue().Sub(t.Commission)
}

// IsBuy returns true if the trade is a buy trade
func (t *Trade) IsBuy() bool {
	return t.Side == OrderSideBuy
}

// IsSell returns true if the trade is a sell trade
func (t *Trade) IsSell() bool {
	return t.Side == OrderSideSell
}

// GetPositionSide returns the position side that this trade would create or modify
func (t *Trade) GetPositionSide() PositionSide {
	switch t.Side {
	case OrderSideBuy:
		return PositionSideLong
	case OrderSideSell:
		return PositionSideShort
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderSide, int(t.Side)))
	}
}

// GetCommissionPercentage returns the commission as a percentage of the total trade value
func (t *Trade) GetCommissionPercentage() decimal.Decimal {
	if t.GetTotalValue().Equal(decimal.Zero) {
		return decimal.Zero
	}
	return t.Commission.Div(t.GetTotalValue()).Mul(decimal.NewFromInt(100))
}

// String returns a string representation of the trade
func (t *Trade) String() string {
	return fmt.Sprintf("Trade{ID: %s, Side: %v, Type: %v, Quantity: %s, Price: %s, Commission: %s}",
		t.ID, t.Side, t.Type, t.Quantity.String(), t.Price.String(), t.Commission.String())
}
