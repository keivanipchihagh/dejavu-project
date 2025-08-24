package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Runner struct {
	*models.Backtest
}

// NewBacktest creates a new backtest instance
func NewBacktest(config *models.BacktestConfig) (*Runner, error) {
	// Create portfolio
	portfolio, err := models.NewPortfolio(config.InitialCapital)
	if err != nil {
		return nil, err
	}

	return &Runner{
		&models.Backtest{
			Id:           uuid.New(),
			Config:       config,
			Portfolio:    portfolio,
			Position:     nil,
			Positions:    make([]*models.Position, 0),
			Trades:       make([]*models.Trade, 0),
			Orders:       make([]*models.Order, 0),
			Signals:      make([]*models.Signal, 0),
			CurrentPrice: decimal.Zero,
			CreatedAt:    time.Now().UTC(),
		},
	}, nil
}

// SetCurrentPrice sets the current market price for the symbol
func (b *Runner) SetCurrentPrice(price decimal.Decimal) {
	b.CurrentPrice = price
	b.updatePosition()
}

// updatePosition updates open position with current price
func (b *Runner) updatePosition() {
	if b.hasPosition() && !b.Position.IsClosed() {
		// Update position with current price
		stopLossHit, takeProfitHit, _ := b.Position.UpdateCurrentPrice(b.CurrentPrice)

		// Check if we need to close the position due to stop-loss or take-profit
		if stopLossHit || takeProfitHit {
			_ = b.closePosition(b.Position)
		}
	}
}

// processSignal processes a single signal
func (b *Runner) processSignal(signal *models.Signal) error {
	switch signal.Side {
	case models.SignalSideBuy:
		if !b.hasPosition() || b.Position.IsClosed() {
			// Open new long position
			return b.openPosition(signal, models.PositionSideLong)
		}
	case models.SignalSideSell:
		if !b.hasPosition() || b.Position.IsClosed() {
			// Open new short position
			return b.openPosition(signal, models.PositionSideShort)
		}
	default:
		return fmt.Errorf("unknown signal type: %v", signal.Side)
	}

	return nil
}

// openPosition opens a new position based on the signal
func (b *Runner) openPosition(signal *models.Signal, side models.PositionSide) error {
	// Calculate position size based on available cash
	positionSize := b.calculatePositionSize(b.CurrentPrice)
	if positionSize.Equal(decimal.Zero) {
		return errors.New("insufficient cash to open position")
	}

	// Create new position
	position, err := models.NewPosition(side, positionSize, b.CurrentPrice, *signal)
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
	trade, err := b.executeOrder(order, positionSize, b.CurrentPrice)
	if err != nil {
		return fmt.Errorf("failed to execute order: %w", err)
	}

	// Update portfolio
	if err := b.Portfolio.AddPosition(position); err != nil {
		return fmt.Errorf("failed to add position to portfolio: %w", err)
	}

	// Update position with current price
	_, _, err = position.UpdateCurrentPrice(b.CurrentPrice)
	if err != nil {
		return fmt.Errorf("failed to update position price: %w", err)
	}

	// Store order and trade
	b.Orders = append(b.Orders, order)
	b.Trades = append(b.Trades, trade)
	b.Position = position

	// Update portfolio metrics
	b.Portfolio.UpdateMetrics()

	return nil
}

// closePosition closes an existing position
func (b *Runner) closePosition(position *models.Position) error {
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
	trade, err := b.executeOrder(order, quantity, b.CurrentPrice)
	if err != nil {
		return fmt.Errorf("failed to execute closing order: %w", err)
	}

	// Close the position
	if err := position.ClosePosition(); err != nil {
		return fmt.Errorf("failed to close position: %w", err)
	}

	// Store order and trade
	b.Orders = append(b.Orders, order)
	b.Trades = append(b.Trades, trade)

	// Update portfolio metrics
	b.Portfolio.UpdateMetrics()

	return nil
}

// executeOrder executes an order and creates a trade
func (b *Runner) executeOrder(order *models.Order, quantity decimal.Decimal, price decimal.Decimal) (*models.Trade, error) {
	// Calculate commission
	commission := b.calculateCommission(price.Mul(quantity))

	// Create trade
	trade, err := models.NewTrade(order.Side, order.Type, quantity, price, order.Id, commission)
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
		if err := b.Portfolio.DeductCash(totalCost); err != nil {
			return nil, fmt.Errorf("failed to deduct cash: %w", err)
		}
	} else {
		// Add cash for sell order
		totalProceeds := price.Mul(quantity).Sub(commission)
		if err := b.Portfolio.AddCash(totalProceeds); err != nil {
			return nil, fmt.Errorf("failed to add cash: %w", err)
		}
	}

	return trade, nil
}

// calculatePositionSize calculates the position size based on available cash
func (b *Runner) calculatePositionSize(price decimal.Decimal) decimal.Decimal {
	availableCash := b.Portfolio.GetAvailableCash()
	if availableCash.Equal(decimal.Zero) || price.Equal(decimal.Zero) {
		return decimal.Zero
	}

	// Use 95% of available cash to leave some buffer
	usableCash := availableCash.Mul(decimal.NewFromFloat(0.95))
	return usableCash.Div(price)
}

// calculateCommission calculates the commission for a trade
func (b *Runner) calculateCommission(tradeValue decimal.Decimal) decimal.Decimal {
	return tradeValue.Mul(b.Config.CommissionPtc)
}

// RunBacktest runs the backtest with the provided signals
func (b *Runner) RunBacktest(signals []*models.Signal) error {
	b.Signals = signals

	// Sort signals by timestamp
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})

	// Process each signal
	for _, signal := range signals {
		b.SetCurrentPrice(signal.Price)

		// Process the signal
		if err := b.processSignal(signal); err != nil {
			return fmt.Errorf("failed to process signal at %v: %w", signal.Timestamp, err)
		}
	}

	return nil
}

// hasPosition returns true if there is an open position
func (b *Runner) hasPosition() bool {
	return b.Position != nil && !b.Position.IsClosed()
}
