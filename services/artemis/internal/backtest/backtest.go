package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type Runner struct {
	*models.Backtest
}

// NewBacktest creates a new backtest instance
func NewBacktest(config *models.BacktestConfig) (*Runner, error) {

	return &Runner{
		&models.Backtest{
			Id:           uuid.New(),
			Config:       config,
			Position:     nil,
			Positions:    make([]*models.Position, 0),
			Trades:       make([]*models.Trade, 0),
			Orders:       make([]*models.Order, 0),
			Signals:      make([]*models.Signal, 0),
			CurrentPrice: decimal.Zero,
			CurrentTime:  time.Now().UTC(),
			CreatedAt:    time.Now().UTC(),
			Cash:         config.InitialCapital,
		},
	}, nil
}

// SetCurrentPrice sets the current market price for the symbol
func (b *Runner) SetCurrentPriceAndTime(price decimal.Decimal, time time.Time) {
	b.CurrentPrice = price
	b.CurrentTime = time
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

// processSignal processes a single trading signal and determines whether to open or close a position.
// The logic is as follows:
// - If the signal is a Buy:
//   - If there is no open position or the current position is closed, open a new long position.
//   - If there is an open position, close it.
//
// - If the signal is a Sell:
//   - If there is no open position or the current position is closed, open a new short position.
//   - If there is an open position, close it.
func (b *Runner) processSignal(signal *models.Signal) error {

	if signal.Side == models.SignalSideBuy {
		// Buy signal
		if !b.hasPosition() || b.Position.IsClosed() {
			// Open new long position
			return b.openPosition(signal, models.PositionSideLong)
		} else {
			// Close existing long position
			if err := b.closePosition(b.Position); err != nil {
				return fmt.Errorf("failed to close long position: %w", err)
			}
		}
	} else {
		// Sell signal
		if !b.hasPosition() || b.Position.IsClosed() {
			// Open new short position
			return b.openPosition(signal, models.PositionSideShort)
		} else {
			// Close existing short position
			if err := b.closePosition(b.Position); err != nil {
				return fmt.Errorf("failed to close short position: %w", err)
			}
		}
	}

	return nil
}

// openPosition opens a new position based on the signal
func (b *Runner) openPosition(signal *models.Signal, side models.PositionSide) error {

	// Calculate position quantity based on available cash
	quantity := b.calculateQuantity(b.CurrentPrice)
	if quantity.Equal(decimal.Zero) {
		return errors.New("insufficient cash to open position")
	}

	// Create new position
	position, err := models.NewPosition(side, quantity, b.CurrentPrice, *signal)
	if err != nil {
		return fmt.Errorf("failed to create position: %w", err)
	}

	// Create order for the position
	orderSide := position.GetOrderSide()
	order, trade, err := models.NewMarketOrder(orderSide, quantity, b.CurrentTime)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	// Execute the order
	trade, err = b.executeOrder(order, quantity, b.CurrentPrice)
	if err != nil {
		return fmt.Errorf("failed to execute order: %w", err)
	}

	// Update portfolio
	b.Backtest.Position = position

	// Update position with current price
	_, _, err = position.UpdateCurrentPrice(b.CurrentPrice)
	if err != nil {
		return fmt.Errorf("failed to update position price: %w", err)
	}

	// Store order and trade
	b.Orders = append(b.Orders, order)
	b.Trades = append(b.Trades, trade)
	b.Positions = append(b.Positions, position)
	b.Position = position

	fmt.Println(b.Position)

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
	order, err := models.NewMarketOrder(orderSide, quantity, b.CurrentTime)
	if err != nil {
		return fmt.Errorf("failed to create closing order: %w", err)
	}

	// Execute the order
	trade, err := b.executeOrder(order, quantity, b.CurrentPrice)
	if err != nil {
		return fmt.Errorf("failed to execute closing order: %w", err)
	}

	// Close the position
	if err := position.ClosePosition(b.CurrentPrice, b.CurrentTime); err != nil {
		return fmt.Errorf("failed to close position: %w", err)
	}

	// Store order and trade
	b.Orders = append(b.Orders, order)
	b.Trades = append(b.Trades, trade)

	return nil
}

// executeOrder executes an order and creates a trade
func (b *Runner) executeOrder(order *models.Order, quantity decimal.Decimal, price decimal.Decimal) (*models.Trade, error) {

	totalValue := price.Mul(quantity)
	commission := b.calculateCommission(totalValue)
	quantityAfterCommission := b.GetQuantityAfterCommission(price, quantity, commission)

	// Create trade
	trade, err := order.Execute(quantityAfterCommission, price, commission, b.CurrentTime)
	if err != nil {
		return nil, fmt.Errorf("failed to create trade: %w", err)
	}

	// Fill the order
	if err := order.Fill(quantityAfterCommission, price, b.CurrentTime); err != nil {
		return nil, fmt.Errorf("failed to fill order: %w", err)
	}

	// Update portfolio cash
	if order.Side == models.OrderSideBuy {
		// Deduct cash for buy order
		amount := totalValue.Sub(commission)
		if err := b.Backtest.DeductCash(amount); err != nil {
			return nil, fmt.Errorf("failed to deduct cash: %w", err)
		}
	} else {
		// Add cash for sell order
		amount := totalValue.Sub(commission)
		if err := b.Backtest.AddCash(amount); err != nil {
			return nil, fmt.Errorf("failed to add cash: %w", err)
		}
	}

	return trade, nil
}

// calculateQuantity calculates the position size based on available cash
func (b *Runner) calculateQuantity(price decimal.Decimal) decimal.Decimal {
	cash := b.Backtest.GetCash()
	return cash.Div(price)
}

// calculateCommission calculates the commission for a trade
func (b *Runner) calculateCommission(tradeValue decimal.Decimal) decimal.Decimal {
	return tradeValue.Mul(b.Config.CommissionPtc)
}

// GetQuantityAfterCommission determines the actual quantity of an asset that can be bought or sold after accounting for commission fees.
// It takes the intended price and quantity, calculates the total trade value, subtracts the commission, and then divides the remaining value by the price.
// This gives the effective quantity that can be transacted after deducting commission costs from the trade.
func (b *Runner) GetQuantityAfterCommission(price decimal.Decimal, quantity decimal.Decimal, commission decimal.Decimal) decimal.Decimal {
	totalValue := price.Mul(quantity)
	totalValue = totalValue.Sub(commission)
	return totalValue.Div(price)
}

// RunBacktest runs the backtest with the provided signals
func (b *Runner) RunBacktest(signals []*models.Signal) error {
	b.Signals = signals

	// Sort signals by timestamp
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].CreatedAt.Before(signals[j].CreatedAt)
	})

	// Process each signal
	for _, signal := range signals {
		logrus.Debugf("Received signal: %v", signal)
		b.SetCurrentPriceAndTime(signal.Price, signal.CreatedAt)

		if b.Backtest.GetCash().Equal(decimal.Zero) {
			logrus.Debugf("Insufficient cash to continue")
			break
		}

		// Process the signal
		if err := b.processSignal(signal); err != nil {
			return fmt.Errorf("failed to process signal at %v: %w", signal.CreatedAt, err)
		}
	}

	return nil
}

// hasPosition returns true if there is an open position
func (b *Runner) hasPosition() bool {
	return b.Position != nil && !b.Position.IsClosed()
}
