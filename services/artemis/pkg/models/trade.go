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
	Quantity float64 `json:"quantity" validate:"required,gt=0"`

	// Price is the actual execution price at which the trade occurred.
	// This field is required and must be greater than 0.
	// This is the market price at the time of execution, which may differ
	// from the order's limit price due to slippage or market conditions.
	// Used for P&L calculations, average price computations, and market analysis.
	Price float64 `json:"price" validate:"required,gt=0"`

	// Commission represents the total trading fees charged for this specific trade.
	// This includes broker fees, exchange fees, and any other transaction costs.
	// Affects net P&L calculations and trading cost analysis.
	// Typically calculated as a percentage of trade value or fixed fee per trade.
	Commission float64 `json:"commission" validate:"gte=0"`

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
//
// Parameters:
//   - side: The direction of the trade (buy/sell)
//   - orderType: The type of order that generated this trade
//   - quantity: The amount executed (must be positive)
//   - price: The execution price (must be positive)
//   - orderID: The ID of the originating order (must not be empty)
//   - commission: The trading fees (must be non-negative)
//
// Returns:
//   - *Trade: A new trade instance with generated ID and timestamps
//   - error: Validation error if any parameter is invalid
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

// GetTotalValue returns the total value of the trade before commission.
// Calculated as: Quantity * Price
//
// This represents the gross value of the trade before any fees are deducted.
// Used for trade size analysis, position sizing calculations, and market impact assessment.
//
// Returns:
//   - float64: The total value of the trade
func (t *Trade) GetTotalValue() float64 {
	return t.Quantity * t.Price
}

// GetNetValue returns the net value after commission deduction.
// Calculated as: TotalValue - Commission
//
// This represents the actual economic value of the trade after all costs.
// Used for net P&L calculations and trading cost analysis.
//
// Returns:
//   - float64: The net value of the trade after commission
func (t *Trade) GetNetValue() float64 {
	return t.GetTotalValue() - t.Commission
}

// IsBuy returns true if the trade is a buy trade.
// Determines the direction of the trade for position calculations.
//
// Returns:
//   - bool: True if the trade side is buy, false otherwise
func (t *Trade) IsBuy() bool {
	return t.Side.IsBuy()
}

// IsSell returns true if the trade is a sell trade.
// Determines the direction of the trade for position calculations.
//
// Returns:
//   - bool: True if the trade side is sell, false otherwise
func (t *Trade) IsSell() bool {
	return t.Side.IsSell()
}

// GetPositionSide returns the position side based on the trade side.
// Maps trade direction to position direction for portfolio management.
//
// Returns:
//   - PositionSide: PositionSideLong for buy trades, PositionSideShort for sell trades
func (t *Trade) GetPositionSide() PositionSide {
	if t.IsBuy() {
		return PositionSideLong
	}
	return PositionSideShort
}

// GetCommissionPercentage returns the commission as a percentage of trade value.
// Calculated as: (Commission / TotalValue) * 100
//
// Used for trading cost analysis and fee structure evaluation.
// Returns 0 if the total value is zero to avoid division by zero.
//
// Returns:
//   - float64: Commission as a percentage of trade value
func (t *Trade) GetCommissionPercentage() float64 {
	if t.GetTotalValue() == 0 {
		return 0
	}
	return (t.Commission / t.GetTotalValue()) * 100
}

// String returns a string representation of the trade for debugging and logging.
// Includes key trade information in a readable format.
//
// Returns:
//   - string: Formatted string representation of the trade
func (t *Trade) String() string {
	return fmt.Sprintf("Trade{ID: %s, Side: %v, Quantity: %.8f, Price: %.8f}",
		t.ID, t.Side, t.Quantity, t.Price)
}
