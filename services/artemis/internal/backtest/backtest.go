package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/shopspring/decimal"
)

// BacktestConfig defines the configuration parameters for running historical
// strategy backtests. This struct encapsulates all the settings needed to
// simulate trading strategy performance using historical market data, including
// capital constraints, transaction costs, risk management rules, and time periods.
type BacktestConfig struct {
	// InitialCapital is the starting capital amount for the backtest.
	// Represents the total funds available at the beginning of the simulation.
	// All position sizing and performance calculations are based on this amount.
	InitialCapital decimal.Decimal `json:"initial_capital"`

	// CommissionPtc is the transaction cost charged per trade as a percentage,
	// expressed as a decimal. Applied to both buy and sell trades to simulate
	// realistic trading costs.
	// Example: A value of 0.001 represents a 0.1% commission per trade.
	CommissionPtc decimal.Decimal `json:"commission"`

	// SlippagePtc is the simulated difference between the expected and actual
	// execution price, expressed as a decimal. It represents the cost of market
	// impact and timing delays.
	// Applied against the trader (increases buy prices, decreases sell prices).
	// Example: A value of 0.0005 represents 0.05% slippage.
	SlippagePtc decimal.Decimal `json:"slippage_ptc"`
}

// Backtest represents a backtesting engine
type Backtest struct {
	config    *BacktestConfig
	portfolio *models.Portfolio
	position  *models.Position
	trades    []*models.Trade
	orders    []*models.Order

	// Current state
	currentDate  time.Time
	currentPrice decimal.Decimal
}

// NewBacktest creates a new backtest instance
func NewBacktest(config *BacktestConfig) (*Backtest, error) {
	// Create portfolio
	portfolio, err := models.NewPortfolio(config.InitialCapital)
	if err != nil {
		return nil, err
	}

	return &Backtest{
		config:    config,
		portfolio: portfolio,
		position:  nil,
		trades:    make([]*models.Trade, 0),
		orders:    make([]*models.Order, 0),
	}, nil
}

// SetCurrentPrice sets the current market price for the symbol
func (b *Backtest) SetCurrentPrice(price decimal.Decimal) {
	b.currentPrice = price
	b.updatePosition()
}

// SetCurrentDate sets the current date for the backtest
func (b *Backtest) SetCurrentDate(date time.Time) {
	b.currentDate = date
}

// updatePosition updates open position with current price
func (b *Backtest) updatePosition() {
	if b.hasPosition() && !b.position.IsClosed() {
		// Update position with current price
		stopLossHit, takeProfitHit, _ := b.position.UpdateCurrentPrice(b.currentPrice)

		// Check if we need to close the position due to stop-loss or take-profit
		if stopLossHit || takeProfitHit {
			_ = b.closePosition(b.position)
		}
	}
}

// processSignal processes a single signal
func (b *Backtest) processSignal(signal *models.Signal) error {
	if !signal.IsActionable() {
		return nil // Skip hold signals
	}

	switch signal.Type {
	case models.SignalTypeBuy:
		if !b.hasPosition() || b.position.IsClosed() {
			// Open new long position
			return b.openPosition(signal, models.PositionSideLong)
		}
	case models.SignalTypeSell:
		if !b.hasPosition() || b.position.IsClosed() {
			// Open new short position
			return b.openPosition(signal, models.PositionSideShort)
		}
	case models.SignalTypeHold:
		// Do nothing for hold signals
		return nil
	default:
		return fmt.Errorf("unknown signal type: %v", signal.Type)
	}

	return nil
}

// openPosition opens a new position based on the signal
func (b *Backtest) openPosition(signal *models.Signal, side models.PositionSide) error {
	// Calculate position size based on available cash
	positionSize := b.calculatePositionSize(b.currentPrice)
	if positionSize.Equal(decimal.Zero) {
		return errors.New("insufficient cash to open position")
	}

	// Create new position
	position, err := models.NewPosition(side, positionSize, b.currentPrice, *signal)
	if err != nil {
		return fmt.Errorf("failed to create position: %w", err)
	}

	// Create order for the position
	orderSide := position.GetOrderSide()
	order, err := models.NewMarketOrder(orderSide, positionSize)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	// Execute the order
	trade, err := b.executeOrder(order, positionSize, b.currentPrice)
	if err != nil {
		return fmt.Errorf("failed to execute order: %w", err)
	}

	// Update portfolio
	if err := b.portfolio.AddPosition(position); err != nil {
		return fmt.Errorf("failed to add position to portfolio: %w", err)
	}

	// Update position with current price
	_, _, err = position.UpdateCurrentPrice(b.currentPrice)
	if err != nil {
		return fmt.Errorf("failed to update position price: %w", err)
	}

	// Store order and trade
	b.orders = append(b.orders, order)
	b.trades = append(b.trades, trade)
	b.position = position

	// Update portfolio metrics
	b.portfolio.UpdateMetrics()

	return nil
}

// closePosition closes an existing position
func (b *Backtest) closePosition(position *models.Position) error {
	if position == nil || position.IsClosed() {
		return errors.New("no open position to close")
	}

	// Calculate quantity to close
	quantity := position.Quantity

	// Create closing order
	orderSide := position.GetOppositeOrderSide()
	order, err := models.NewMarketOrder(orderSide, quantity)
	if err != nil {
		return fmt.Errorf("failed to create closing order: %w", err)
	}

	// Execute the order
	trade, err := b.executeOrder(order, quantity, b.currentPrice)
	if err != nil {
		return fmt.Errorf("failed to execute closing order: %w", err)
	}

	// Close the position
	if err := position.ClosePosition(); err != nil {
		return fmt.Errorf("failed to close position: %w", err)
	}

	// Store order and trade
	b.orders = append(b.orders, order)
	b.trades = append(b.trades, trade)

	// Update portfolio metrics
	b.portfolio.UpdateMetrics()

	return nil
}

// executeOrder executes an order and creates a trade
func (b *Backtest) executeOrder(order *models.Order, quantity decimal.Decimal, price decimal.Decimal) (*models.Trade, error) {
	// Calculate commission
	commission := b.calculateCommission(price.Mul(quantity))

	// Create trade
	trade, err := models.NewTrade(order.Side, order.Type, quantity, price, order.ID, commission)
	if err != nil {
		return nil, fmt.Errorf("failed to create trade: %w", err)
	}

	// Fill the order
	if err := order.Fill(quantity, price); err != nil {
		return nil, fmt.Errorf("failed to fill order: %w", err)
	}

	// Update portfolio cash
	if order.Side == models.OrderSideBuy {
		// Deduct cash for buy order
		totalCost := price.Mul(quantity).Add(commission)
		if err := b.portfolio.DeductCash(totalCost); err != nil {
			return nil, fmt.Errorf("failed to deduct cash: %w", err)
		}
	} else {
		// Add cash for sell order
		totalProceeds := price.Mul(quantity).Sub(commission)
		if err := b.portfolio.AddCash(totalProceeds); err != nil {
			return nil, fmt.Errorf("failed to add cash: %w", err)
		}
	}

	return trade, nil
}

// calculatePositionSize calculates the position size based on available cash
func (b *Backtest) calculatePositionSize(price decimal.Decimal) decimal.Decimal {
	availableCash := b.portfolio.GetAvailableCash()
	if availableCash.Equal(decimal.Zero) || price.Equal(decimal.Zero) {
		return decimal.Zero
	}

	// Use 95% of available cash to leave some buffer
	usableCash := availableCash.Mul(decimal.NewFromFloat(0.95))
	return usableCash.Div(price)
}

// calculateCommission calculates the commission for a trade
func (b *Backtest) calculateCommission(tradeValue decimal.Decimal) decimal.Decimal {
	return tradeValue.Mul(b.config.CommissionPtc)
}

// RunBacktest runs the backtest with the provided signals
func (b *Backtest) RunBacktest(signals []*models.Signal) error {
	// Sort signals by timestamp
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})

	// Process each signal
	for _, signal := range signals {
		// Set current date and price from signal
		b.SetCurrentDate(signal.Timestamp)
		b.SetCurrentPrice(signal.Price)

		// Process the signal
		if err := b.processSignal(signal); err != nil {
			return fmt.Errorf("failed to process signal at %v: %w", signal.Timestamp, err)
		}
	}

	return nil
}

// GetPosition returns the current position
func (b *Backtest) GetPosition() *models.Position {
	return b.position
}

// GetTrades returns all executed trades
func (b *Backtest) GetTrades() []*models.Trade {
	return b.trades
}

// GetOrders returns all orders
func (b *Backtest) GetOrders() []*models.Order {
	return b.orders
}

// hasPosition returns true if there is an open position
func (b *Backtest) hasPosition() bool {
	return b.position != nil && !b.position.IsClosed()
}
