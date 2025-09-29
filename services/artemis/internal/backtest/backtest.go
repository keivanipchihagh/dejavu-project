package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type BacktestModule struct {
	*models.Backtest
}

// BacktestModule creates a new backtest instance
func NewBacktestModule(configs *models.BacktestConfigs) (*BacktestModule, error) {

	return &BacktestModule{
		&models.Backtest{
			Configs:      configs,
			Position:     nil,
			Trades:       make([]*models.Trade, 0),
			Orders:       make([]*models.Order, 0),
			Signals:      make([]models.Signal, 0),
			CurrentPrice: decimal.Zero,
			CurrentTime:  time.Now().UTC(),
			CreatedAt:    time.Now().UTC(),
			Cash:         configs.InitialCapital,
		},
	}, nil
}

// processSignal processes a single trading signal and determines whether to open or close a position.
// The logic is as follows:
// - If the signal is a Buy:
//   - If there is no open position, open a new long position.
//   - If there is an open short position, close it and open a new long position.
//   - If there is an open long position, do nothing (already long).
//
// - If the signal is a Sell:
//   - If there is no open position, open a new short position.
//   - If there is an open long position, close it and open a new short position.
//   - If there is an open short position, do nothing (already short).
func (b *BacktestModule) processSignal(signal models.Signal) error {

	if signal.Side == models.SignalSideBuy {
		// Buy signal
		if !b.hasPosition() {
			// No position, open new long position
			return b.openPosition(signal, models.PositionSideLong)
		} else if b.Position.IsShort() {
			// Close existing short position and open long position
			if err := b.closePosition(b.Position); err != nil {
				return fmt.Errorf("failed to close short position: %w", err)
			}
			return b.openPosition(signal, models.PositionSideLong)
		}
		// Already long, do nothing
	} else {
		// Sell signal
		if !b.hasPosition() {
			// No position, open new short position
			return b.openPosition(signal, models.PositionSideShort)
		} else if b.Position.IsLong() {
			// Close existing long position and open short position
			if err := b.closePosition(b.Position); err != nil {
				return fmt.Errorf("failed to close long position: %w", err)
			}
			return b.openPosition(signal, models.PositionSideShort)
		}
		// Already short, do nothing
	}

	return nil
}

// openPosition opens a new position based on the signal
func (b *BacktestModule) openPosition(signal models.Signal, side models.PositionSide) error {

	// Calculate position quantity based on available cash (accounting for commission)
	var quantity decimal.Decimal
	if side == models.PositionSideLong {
		// For long positions, we're limited by available cash
		quantity = b.calculateQuantityWithCommission(signal.Price)
		if quantity.LessThanOrEqual(decimal.Zero) {
			return errors.New("insufficient cash to open long position")
		}
	} else {
		// For short positions, we can use all available cash as collateral
		// This is a simplification - in reality, margin requirements would apply
		quantity = b.calculateQuantity(signal.Price)
		if quantity.LessThanOrEqual(decimal.Zero) {
			return errors.New("insufficient cash to open short position")
		}
	}

	// Create new position
	position, err := models.NewPosition(side, quantity, signal.Price, signal.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create position: %w", err)
	}

	// Create order for the position
	orderSide := position.GetOrderSide()
	order, _, err := models.NewMarketOrder(signal.Price, quantity, b.Configs.CommissionPtc, orderSide, signal.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	// Execute the market order immediately at signal price to obtain the trade
	trade, err := order.Fill(signal.Price, b.Configs.CommissionPtc, signal.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to fill order: %w", err)
	}

	// Handle cash flow based on position type
	if side == models.PositionSideLong {
		// Long position: deduct cash (we're buying)
		notional := quantity.Mul(signal.Price)
		commission := notional.Mul(b.Configs.CommissionPtc)
		totalCost := notional.Add(commission)
		if err := b.Backtest.DeductCash(totalCost); err != nil {
			return fmt.Errorf("failed to deduct cash for long position: %w", err)
		}
	} else {
		// Short position: add cash (we're selling borrowed shares)
		notional := quantity.Mul(signal.Price)
		commission := notional.Mul(b.Configs.CommissionPtc)
		proceeds := notional.Sub(commission)
		if err := b.Backtest.AddCash(proceeds); err != nil {
			return fmt.Errorf("failed to add cash for short position: %w", err)
		}
	}

	// Update portfolio
	b.Backtest.Position = position

	// Store order and trade
	b.Orders = append(b.Orders, order)
	b.Trades = append(b.Trades, trade)

	return nil
}

// closePosition closes an existing position
func (b *BacktestModule) closePosition(position *models.Position) error {
	if position == nil || position.IsClosed() {
		return errors.New("no open position to close")
	}

	// Calculate quantity to close
	quantity := position.Quantity

	// Create closing order
	orderSide := position.GetOppositeOrderSide()
	order, _, err := models.NewMarketOrder(b.CurrentPrice, quantity, b.Configs.CommissionPtc, orderSide, b.CurrentTime)
	if err != nil {
		return fmt.Errorf("failed to create closing order: %w", err)
	}
	// Execute the market order immediately at current price to obtain the trade
	trade, err := order.Fill(b.CurrentPrice, b.Configs.CommissionPtc, b.CurrentTime)
	if err != nil {
		return fmt.Errorf("failed to fill closing order: %w", err)
	}

	// Calculate realized PnL before closing
	realizedPnL := position.GetUnrealizedPnL(b.CurrentPrice)

	// Close the position
	if err := position.Close(b.CurrentPrice, b.CurrentTime); err != nil {
		return fmt.Errorf("failed to close position: %w", err)
	}

	// For closing, we get cash back from selling
	// The proceeds are the trade value minus commission
	proceeds := trade.GetNetValue()

	// For short positions, we need to handle cash differently
	// For long positions: we get proceeds from selling
	// For short positions: we pay back the borrowed amount
	if position.IsLong() {
		// Long position: we sell and get cash
		if err := b.Backtest.AddCash(proceeds); err != nil {
			return fmt.Errorf("failed to add cash from closing long position: %w", err)
		}
	} else {
		// Short position: we buy back to cover; deduct buy-to-cover notional plus commission
		notional := quantity.Mul(b.CurrentPrice)
		commission := notional.Mul(b.Configs.CommissionPtc)
		totalCost := notional.Add(commission)
		if err := b.Backtest.DeductCash(totalCost); err != nil {
			return fmt.Errorf("failed to deduct cash for closing short position: %w", err)
		}
	}

	// Store order and trade
	b.Orders = append(b.Orders, order)
	b.Trades = append(b.Trades, trade)

	logrus.Debugf("Closed %s position: quantity=%s, entry_price=%s, exit_price=%s, realized_pnl=%s",
		map[models.PositionSide]string{models.PositionSideLong: "LONG", models.PositionSideShort: "SHORT"}[position.Side],
		quantity, position.EntryPrice, b.CurrentPrice, realizedPnL)

	return nil
}

// NOTE: executeOrder method removed as order execution is now handled
// directly in openPosition and closePosition methods to avoid double
// cash accounting and ensure proper portfolio management.

// calculateQuantity calculates the position size based on available cash
func (b *BacktestModule) calculateQuantity(price decimal.Decimal) decimal.Decimal {
	cash := b.Backtest.GetCash()
	return cash.Div(price)
}

// calculateQuantityWithCommission calculates the position size accounting for commission fees
func (b *BacktestModule) calculateQuantityWithCommission(price decimal.Decimal) decimal.Decimal {
	cash := b.Backtest.GetCash()

	// We need to solve: cash = quantity * price * (1 + commission_ptc)
	// Therefore: quantity = cash / (price * (1 + commission_ptc))
	priceWithCommission := price.Mul(decimal.NewFromInt(1).Add(b.Configs.CommissionPtc))
	if priceWithCommission.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero
	}

	return cash.Div(priceWithCommission)
}

// GetQuantityAfterCommission determines the actual quantity of an asset that can be bought or sold after accounting for commission fees.
// It takes the intended price and quantity, calculates the total trade value, subtracts the commission, and then divides the remaining value by the price.
// This gives the effective quantity that can be transacted after deducting commission costs from the trade.
func (b *BacktestModule) GetQuantityAfterCommission(price decimal.Decimal, quantity decimal.Decimal, commission decimal.Decimal) decimal.Decimal {
	// Deprecated: quantity handling now occurs within order.Fill without mutating quantity
	return quantity
}

// Run runs the backtest with the provided signals
func (b *BacktestModule) Run(signals []models.Signal) (*models.Backtest, error) {
	b.Signals = signals

	logrus.Infof("Starting backtest with %d signals, initial capital: %s", len(signals), b.Configs.InitialCapital)

	// Sort signals by timestamp ascending
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].CreatedAt.Before(signals[j].CreatedAt)
	})

	// Process each signal
	for i, signal := range signals {
		logrus.Debugf("Processing signal %d/%d: %v", i+1, len(signals), signal)

		// Update current price and time from signal
		b.CurrentPrice = signal.Price
		b.CurrentTime = signal.CreatedAt

		// Process the signal
		if err := b.processSignal(signal); err != nil {
			logrus.Errorf("Failed to process signal at %v: %v", signal.CreatedAt, err)
			return nil, fmt.Errorf("failed to process signal at %v: %w", signal.CreatedAt, err)
		}
	}

	return &models.Backtest{
		Id:           b.Id,
		Configs:      b.Configs,
		Position:     b.Position,
		Trades:       b.Trades,
		Orders:       b.Orders,
		Signals:      b.Signals,
		Candlesticks: b.Candlesticks,
		Cash:         b.Cash,
		CurrentPrice: b.CurrentPrice,
		CurrentTime:  b.CurrentTime,
		CreatedAt:    b.CreatedAt,
	}, nil
}

// hasPosition returns true if there is an open position
func (b *BacktestModule) hasPosition() bool {
	return b.Position != nil && !b.Position.IsClosed()
}
