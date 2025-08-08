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
	// Example: 100000.0 starts the backtest with $100,000.
	InitialCapital float64 `json:"initial_capital"`

	// CommissionPtc is the transaction cost charged per trade as a percentage.
	// Applied to both buy and sell trades to simulate realistic trading costs.
	// Expressed as percentage (e.g., 0.1 means 10% commission per trade).
	CommissionPercentage float64 `json:"commission"`

	// SlippagePercentage is the difference between expected and actual execution price.
	// Represents the cost of market impact and timing delays in execution.
	// Expressed as percentage of trade value (e.g., 0.05 means 0.5% slippage).
	// Applied against the trader (increases buy prices, decreases sell prices).
	SlippagePercentage float64 `json:"slippage_ptc"`

	// StopLoss is the automatic exit threshold for losing positions.
	// Expressed as percentage loss from entry price (e.g., 0.05 means 5% stop loss).
	// When a position moves against the trader by this amount, it's automatically closed.
	// Helps limit maximum loss per trade and prevents catastrophic losses.
	StopLoss float64 `json:"stop_loss"`

	// TakeProfit is the automatic exit threshold for winning positions.
	// Expressed as percentage gain from entry price (e.g., 0.15 means 15% take profit).
	// When a position moves in favor of the trader by this amount, it's automatically closed.
	// Helps lock in profits and prevent giving back gains.
	TakeProfit float64 `json:"take_profit"`
}

// Backtest represents a backtesting engine
type Backtest struct {
	config    *BacktestConfig
	portfolio *models.Portfolio
	position  *models.Position
	trades    []*models.Trade
	orders    []*models.Order
	equity    []float64 // Portfolio value over time
	drawdown  []float64 // Drawdown over time
	peak      float64   // Peak portfolio value

	// Current state
	currentDate  time.Time
	currentPrice float64

	// Statistics
	totalTrades   int
	winningTrades int
	losingTrades  int
	totalPnL      float64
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
		equity:    make([]float64, 0),
		drawdown:  make([]float64, 0),
		peak:      config.InitialCapital,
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
		stopLossHit, takeProfitHit, _ := b.position.UpdateCurrentPrice(b.currentPrice)
		if stopLossHit || takeProfitHit {
			_ = b.closePosition(b.position)
		}
	}
}

// updateEquity updates the equity curve and drawdown
func (b *Backtest) updateEquity() {
	// Update total value
	totalValue := b.portfolio.Cash
	if b.hasPosition() && !b.position.IsClosed() {
		totalValue += b.position.GetPositionValue()
	}

	// Update peak and metrics
	b.peak = max(b.peak, totalValue)
	currentDrawdown := (b.peak - totalValue) / b.peak
	b.drawdown = append(b.drawdown, currentDrawdown)
	b.equity = append(b.equity, totalValue)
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
	order, err := models.NewMarketOrder(orderSide, positionSize, *signal)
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

	// Apply stop-loss / take-profit
	if b.config.StopLoss > 0 {
		if side.IsLong() {
			_ = position.SetStopLoss(execPrice * (1 - b.config.StopLoss))
		} else {
			_ = position.SetStopLoss(execPrice * (1 + b.config.StopLoss))
		}
	}
	if b.config.TakeProfit > 0 {
		if side.IsLong() {
			_ = position.SetTakeProfit(execPrice * (1 + b.config.TakeProfit))
		} else {
			_ = position.SetTakeProfit(execPrice * (1 - b.config.TakeProfit))
		}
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
	order, err := models.NewMarketOrder(orderSide, position.Quantity, position.Signal)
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
	switch position.Side {
	case models.PositionSideLong:
		// Sell to close long -> receive proceeds minus commission
		if err := b.portfolio.AddCash(position.Quantity*execPrice - commission); err != nil {
			return err
		}
	case models.PositionSideShort:
		// Buy back to close short -> pay cost plus commission
		if err := b.portfolio.DeductCash(position.Quantity*execPrice + commission); err != nil {
			return err
		}
	}

	// Calculate realized PnL (unrealized already reflects execPrice) minus commission
	pnl := position.GetPnL() - commission
	b.totalPnL += pnl

	if pnl > 0 {
		b.winningTrades++
	} else if pnl < 0 {
		b.losingTrades++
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
		executionPrice = price * (1 + b.config.SlippagePercentage)
	} else {
		executionPrice = price * (1 - b.config.SlippagePercentage)
	}

	// Calculate commission
	commission := quantity * executionPrice * (b.config.CommissionPercentage / 100)

	// Create trade
	trade, err := models.NewTrade(
		order.Side,
		order.Type,
		quantity,
		executionPrice,
		order.ID,
		commission,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create trade: %w", err)
	}

	// Update order status
	err = order.Fill(quantity, executionPrice)
	if err != nil {
		return nil, fmt.Errorf("failed to fill order: %w", err)
	}

	// Statistics
	b.totalTrades++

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

	// Sort signals by timestamp
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})

	// Initialize equity curve
	b.equity = append(b.equity, b.config.InitialCapital)
	b.drawdown = append(b.drawdown, 0)

	// Process each signal
	for _, signal := range signals {
		// Update current state
		b.SetCurrentDate(signal.Timestamp)
		b.SetCurrentPrice(signal.Price)

		// Process signal
		if err := b.processSignal(signal); err != nil {
			return fmt.Errorf("error processing signal at %v: %w", signal.Timestamp, err)
		}

		// Update metrics
		b.updateEquity()
	}

	// Close any remaining position at the end
	if b.hasPosition() && !b.position.IsClosed() {
		if err := b.closePosition(b.position); err != nil {
			return fmt.Errorf("error closing final position: %w", err)
		}
	}

	return nil
}

// GetEquityCurve returns the equity curve data
func (b *Backtest) GetEquityCurve() []float64 {
	return b.equity
}

// GetDrawdownCurve returns the drawdown curve data
func (b *Backtest) GetDrawdownCurve() []float64 {
	return b.drawdown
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
