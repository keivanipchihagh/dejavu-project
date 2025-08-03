package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/sirupsen/logrus"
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

	// Commission is the transaction cost charged per trade as a percentage.
	// Applied to both buy and sell trades to simulate realistic trading costs.
	// Expressed as percentage (e.g., 0.1 means 0.1% commission per trade).
	// Example: 0.1 means $100 commission on a $100,000 trade.
	Commission float64 `json:"commission"`

	// Slippage is the difference between expected and actual execution price.
	// Represents the cost of market impact and timing delays in execution.
	// Expressed as percentage of trade value (e.g., 0.05 means 0.05% slippage).
	// Applied against the trader (increases buy prices, decreases sell prices).
	// Example: 0.05 means 0.05% worse execution than the theoretical price.
	Slippage float64 `json:"slippage"`

	// MaxPositionSize is the maximum position size as a percentage of current capital.
	// Prevents over-concentration in any single position during the backtest.
	// Expressed as floating point percentage (e.g., 0.1 means max 10% of capital per position).
	// Dynamically calculated based on current portfolio value, not initial capital.
	MaxPositionSize float64 `json:"max_position_size"`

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
func NewBacktest(config *BacktestConfig) *Backtest {
	// Create portfolio
	portfolio := models.NewPortfolio(config.InitialCapital, models.RiskLevelMedium)

	return &Backtest{
		config:    config,
		portfolio: portfolio,
		position:  nil,
		trades:    make([]*models.Trade, 0),
		orders:    make([]*models.Order, 0),
		equity:    make([]float64, 0),
		drawdown:  make([]float64, 0),
		peak:      config.InitialCapital,
	}
}

// SetCurrentPrice sets the current market price for the symbol
func (b *Backtest) SetCurrentPrice(price float64) {
	b.currentPrice = price
	b.updatePosition()
	b.updateEquity()
}

// SetCurrentDate sets the current date for the backtest
func (b *Backtest) SetCurrentDate(date time.Time) {
	b.currentDate = date
}

// updatePosition updates open position with current price
func (b *Backtest) updatePosition() {
	if !b.position.IsClosed() {
		b.position.UpdateCurrentPrice(b.currentPrice)
	}
}

// updateEquity updates the equity curve and drawdown
func (b *Backtest) updateEquity() {
	// Update total value
	totalValue := b.portfolio.Cash
	if !b.position.IsClosed() {
		totalValue += b.position.GetPositionValue()
	}

	// Update portfolio
	b.portfolio.UpdateTotalValue([]*models.Position{b.position})
	b.portfolio.UpdatePnL([]*models.Position{b.position})

	// Update peak
	b.peak = max(b.peak, totalValue)
	// Update drawdown
	currentDrawdown := (b.peak - totalValue) / b.peak
	b.drawdown = append(b.drawdown, currentDrawdown)
	// Update equity
	b.equity = append(b.equity, totalValue)
}

// processSignal processes a single signal
func (b *Backtest) processSignal(signal *models.Signal) error {
	if !signal.IsActionable() {
		return nil // Skip hold signals
	}

	switch signal.Type {
	case models.SignalTypeBuy:
		if b.position.IsClosed() {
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
		if b.position.IsClosed() {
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
	// Calculate position size based on risk management
	positionSize := b.calculatePositionSize(signal.Price)

	// Check if we have enough capital
	if b.portfolio.Cash < positionSize*signal.Price {
		return errors.New("insufficient capital to open position")
	}

	// Create position
	position := models.NewPosition(
		side,
		positionSize,
		signal.Price,
		*signal,
	)

	// Create order
	orderSide := models.OrderSideBuy
	if side == models.PositionSideShort {
		orderSide = models.OrderSideSell
	}

	order := models.NewOrder(
		orderSide,
		models.OrderTypeMarket,
		positionSize,
		signal.Price,
		*signal,
	)

	// Execute trade
	trade := b.executeTrade(order, positionSize, signal.Price)

	// Update portfolio
	b.portfolio.DeductCash(positionSize * signal.Price)

	// Store position and trade
	b.position = position
	b.trades = append(b.trades, trade)
	b.orders = append(b.orders, order)

	return nil
}

// closePosition closes an existing position
func (b *Backtest) closePosition(position *models.Position) error {
	if position.IsClosed() {
		return errors.New("position is already closed")
	}

	// Create closing order
	orderSide := position.GetOppositeOrderSide()
	order := models.NewOrder(
		orderSide,
		models.OrderTypeMarket,
		float64(position.Quantity),
		b.currentPrice,
		position.Signal,
	)

	// Execute trade
	trade := b.executeTrade(order, float64(position.Quantity), b.currentPrice)

	// Calculate PnL
	pnl := position.PnL
	b.totalPnL += pnl

	// Update portfolio
	b.portfolio.AddCash(position.GetPositionValue())

	// Update statistics
	b.totalTrades++
	if pnl > 0 {
		b.winningTrades++
	} else if pnl < 0 {
		b.losingTrades++
	}

	// Close position
	position.ClosePosition()

	// Store trade and order
	b.trades = append(b.trades, trade)
	b.orders = append(b.orders, order)

	return nil
}

// executeTrade executes a trade and returns the trade object
func (b *Backtest) executeTrade(order *models.Order, quantity float64, price float64) *models.Trade {
	// Apply slippage
	executionPrice := price
	if order.Side == models.OrderSideBuy {
		executionPrice = price * (1 + b.config.Slippage/100)
	} else {
		executionPrice = price * (1 - b.config.Slippage/100)
	}

	// Calculate commission
	commission := quantity * executionPrice * b.config.Commission / 100

	// Create trade
	trade := models.NewTrade(
		order.Side,
		order.Type,
		quantity,
		executionPrice,
		order.ID,
		commission,
	)

	// Update order
	order.Fill(quantity)

	return trade
}

// calculatePositionSize calculates the position size based on risk management
func (b *Backtest) calculatePositionSize(price float64) float64 {
	// Use max position size as percentage of capital
	maxPositionValue := b.portfolio.TotalValue * b.config.MaxPositionSize / 100
	return maxPositionValue / price
}

// RunBacktest runs the complete backtest
func (b *Backtest) RunBacktest(signals []*models.Signal) error {
	// Sort signals by timestamp
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})

	// Initialize equity curve
	b.equity = append(b.equity, b.config.InitialCapital)
	b.drawdown = append(b.drawdown, 0)

	// Process each signal
	for _, signal := range signals {
		b.SetCurrentDate(signal.Timestamp)
		b.SetCurrentPrice(signal.Price)

		if err := b.processSignal(signal); err != nil {
			return fmt.Errorf("error processing signal at %v: %w", signal.Timestamp, err)
		}

		b.updateEquity()
	}

	// Close the position at the end
	if !b.position.IsClosed() {
		if err := b.closePosition(b.position); err != nil {
			logrus.WithError(err).Errorf("error closing position")
			return err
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
