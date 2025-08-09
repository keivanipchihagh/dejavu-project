package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// BacktestConfig defines the configuration parameters for running historical
// strategy backtests. This struct encapsulates all the settings needed to
// simulate trading strategy performance using historical market data, including
// capital constraints, transaction costs, risk management rules, and time periods.
type BacktestConfig struct {
	// InitialCapital is the starting capital amount for the backtest.
	// Represents the total funds available at the beginning of the simulation.
	// All position sizing and performance calculations are based on this amount.
	InitialCapital float64 `json:"initial_capital"`

	// CommissionPtc is the transaction cost charged per trade as a percentage,
	// expressed as a decimal. Applied to both buy and sell trades to simulate
	// realistic trading costs.
	// Example: A value of 0.001 represents a 0.1% commission per trade.
	CommissionPtc float64 `json:"commission"`

	// SlippagePtc is the simulated difference between the expected and actual
	// execution price, expressed as a decimal. It represents the cost of market
	// impact and timing delays.
	// Applied against the trader (increases buy prices, decreases sell prices).
	// Example: A value of 0.0005 represents 0.05% slippage.
	SlippagePtc float64 `json:"slippage_ptc"`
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
	currentPrice float64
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
func (b *Backtest) SetCurrentPrice(price float64) {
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
		} else if b.position.IsShort() {
			// Close short position and open long
			if err := b.closePosition(b.position); err != nil {
				return err
			}
			return b.openPosition(signal, models.PositionSideLong)
		}
		// If already long, the signal is ignored (no pyramiding).

	case models.SignalTypeSell:
		if !b.hasPosition() || b.position.IsClosed() {
			// Open new short position
			return b.openPosition(signal, models.PositionSideShort)
		} else if b.position.IsLong() {
			// Close long position and open short
			if err := b.closePosition(b.position); err != nil {
				return err
			}
			return b.openPosition(signal, models.PositionSideShort)
		}
		// If already short, the signal is ignored (no pyramiding).
	}

	return nil
}

// openPosition opens a new position
func (b *Backtest) openPosition(signal *models.Signal, side models.PositionSide) error {
	// Determine position size (currently uses all available cash)
	positionSize := b.calculatePositionSize(signal.Price)
	if positionSize <= 0 {
		return errors.New("position size cannot be zero")
	}

	// Build a market order using the raw signal price (pre-slippage)
	orderSide := side.GetOrderSide()
	order, err := models.NewMarketOrder(orderSide, positionSize)
	if err != nil {
		return err
	}

	// Execute order to obtain actual fill price and commission
	trade, err := b.executeOrder(order, order.Quantity, signal.Price)
	if err != nil {
		return err
	}

	execPrice := trade.Price
	commission := trade.Commission

	// Cash adjustments based on side
	if side.IsShort() {
		// Short: cash increases by proceeds minus commission
		if err := b.portfolio.AddCash(positionSize*execPrice - commission); err != nil {
			return err
		}
	} else {
		// Long: cash decreases by cost plus commission
		if err := b.portfolio.DeductCash(positionSize*execPrice + commission); err != nil {
			return err
		}
	}

	// Create position with executed price
	position, err := models.NewPosition(side, positionSize, execPrice, *signal)
	if err != nil {
		return err
	}

	// Apply stop-loss / take-profit from signal values
	// The signal's StopLoss and TakeProfit are actual price values (not percentages).
	if signal.HasStopLoss() {
		stopLossPrice := *signal.GetStopLoss()
		_ = position.SetStopLoss(stopLossPrice)
		_ = order.SetStopLoss(stopLossPrice)
	}
	if signal.HasTakeProfit() {
		takeProfitPrice := *signal.GetTakeProfit()
		_ = position.SetTakeProfit(takeProfitPrice)
		_ = order.SetTakeProfit(takeProfitPrice)
	}

	// Book-keeping
	b.position = position
	b.trades = append(b.trades, trade)
	b.orders = append(b.orders, order)

	return nil
}

// closePosition closes an existing position
func (b *Backtest) closePosition(position *models.Position) error {
	// Validate
	if position.IsClosed() {
		return errors.New("position is already closed")
	}

	// Build market order to close
	orderSide := position.GetOppositeOrderSide()
	order, err := models.NewMarketOrder(orderSide, position.Quantity)
	if err != nil {
		return err
	}

	// Execute order
	trade, err := b.executeOrder(order, order.Quantity, b.currentPrice)
	if err != nil {
		return err
	}

	execPrice := trade.Price
	commission := trade.Commission

	// Cash impact opposite to opening logic
	if position.IsLong() {
		// Sell to close long -> receive proceeds minus commission
		if err := b.portfolio.AddCash(position.Quantity*execPrice - commission); err != nil {
			return err
		}
	} else {
		// Buy back to close short -> pay cost plus commission
		if err := b.portfolio.DeductCash(position.Quantity*execPrice + commission); err != nil {
			return err
		}
	}

	// Mark as closed
	_ = position.ClosePosition()

	// Book keeping
	b.trades = append(b.trades, trade)
	b.orders = append(b.orders, order)

	return nil
}

// executeOrder executes a trade and returns the trade object
func (b *Backtest) executeOrder(order *models.Order, quantity float64, price float64) (*models.Trade, error) {
	if quantity <= 0 {
		return nil, errors.New("invalid order quantity: must be positive")
	}
	if price <= 0 {
		return nil, errors.New("invalid order price: must be positive")
	}

	// Apply slippage
	executionPrice := price
	if order.IsBuy() {
		executionPrice = price * (1 + b.config.SlippagePtc)
	} else {
		executionPrice = price * (1 - b.config.SlippagePtc)
	}

	// Calculate commission
	commission := quantity * executionPrice * b.config.CommissionPtc

	// Create trade
	trade, err := models.NewTrade(order.Side, order.Type, quantity, executionPrice, order.ID, commission)
	if err != nil {
		return nil, fmt.Errorf("failed to create trade: %w", err)
	}

	// Update order status
	err = order.Fill(quantity, executionPrice)
	if err != nil {
		return nil, fmt.Errorf("failed to fill order: %w", err)
	}

	return trade, nil
}

// calculatePositionSize calculates the position size based on risk management
func (b *Backtest) calculatePositionSize(price float64) float64 {
	return b.portfolio.Cash / price
}

// RunBacktest runs the complete backtest
func (b *Backtest) RunBacktest(signals []*models.Signal) error {
	if len(signals) == 0 {
		return errors.New("no signals provided")
	}

	// Sort signals by timestamp to ensure chronological processing.
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})

	// The backtest processes signals sequentially. For each signal, it first updates
	// the current market price and checks if any open positions should be closed due
	// to stop-loss or take-profit triggers. This check happens *before* processing
	// the signal itself.
	//
	// IMPORTANT: This approach uses the price from the current signal to evaluate
	// the state of a position opened by a *previous* signal. This implies that the
	// price data is point-in-time and can lead to look-ahead bias if not handled
	// carefully. The model assumes that the price remains constant between signals,
	// and the SL/TP check is only performed at the moment a new signal arrives.
	// For a more accurate backtest that avoids this bias, high/low price data
	// for the interval between signals would be required.
	for _, signal := range signals {
		// Update current state with data from the new signal.
		b.SetCurrentDate(signal.Timestamp)
		b.SetCurrentPrice(signal.Price) // This triggers SL/TP checks.

		// Process the signal for potential trading actions.
		if err := b.processSignal(signal); err != nil {
			return fmt.Errorf("error processing signal at %v: %w", signal.Timestamp, err)
		}
	}

	// After processing all signals, close any remaining open position at the last
	// known price.
	if b.hasPosition() && !b.position.IsClosed() {
		if err := b.closePosition(b.position); err != nil {
			return fmt.Errorf("error closing final position: %w", err)
		}
	}

	return nil
}

// GetPositions returns position
func (b *Backtest) GetPosition() *models.Position {
	return b.position
}

// GetTrades returns all trades
func (b *Backtest) GetTrades() []*models.Trade {
	return b.trades
}

// GetOrders returns all orders
func (b *Backtest) GetOrders() []*models.Order {
	return b.orders
}

// hasPosition checks if there is an active position
func (b *Backtest) hasPosition() bool {
	return b.position != nil
}
