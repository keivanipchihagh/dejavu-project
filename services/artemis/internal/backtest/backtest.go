package backtest

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// BacktestResult represents the result of a backtest run
type BacktestResult struct {
	// Basic information
	StartDate   time.Time     `json:"start_date"`
	EndDate     time.Time     `json:"end_date"`
	Duration    time.Duration `json:"duration"`
	TotalTrades int           `json:"total_trades"`

	// Performance metrics
	InitialCapital float64 `json:"initial_capital"`
	FinalCapital   float64 `json:"final_capital"`
	TotalReturn    float64 `json:"total_return"`
	TotalPnL       float64 `json:"total_pnl"`

	// Risk metrics
	MaxDrawdown  float64 `json:"max_drawdown"`
	SharpeRatio  float64 `json:"sharpe_ratio"`
	SortinoRatio float64 `json:"sortino_ratio"`
	Volatility   float64 `json:"volatility"`

	// Trade statistics
	WinRate      float64 `json:"win_rate"`
	ProfitFactor float64 `json:"profit_factor"`
	AvgWin       float64 `json:"avg_win"`
	AvgLoss      float64 `json:"avg_loss"`
	LargestWin   float64 `json:"largest_win"`
	LargestLoss  float64 `json:"largest_loss"`

	// Position tracking
	OpenPositions   []*models.Position `json:"open_positions"`
	ClosedPositions []*models.Position `json:"closed_positions"`

	// Trade history
	Trades []*models.Trade `json:"trades"`
	Orders []*models.Order `json:"orders"`

	// Analytics
	Analytics *models.Analytics `json:"analytics"`

	// Metadata
	StrategyName string    `json:"strategy_name"`
	Symbol       string    `json:"symbol"`
	CreatedAt    time.Time `json:"created_at"`
}

// BacktestConfig holds configuration for the backtest
type BacktestConfig struct {
	// Basic settings
	InitialCapital float64 `json:"initial_capital"`
	Commission     float64 `json:"commission"` // Commission as percentage (e.g., 0.1 for 0.1%)
	Slippage       float64 `json:"slippage"`   // Slippage as percentage

	// Risk management
	MaxPositionSize float64 `json:"max_position_size"` // As percentage of capital
	StopLoss        float64 `json:"stop_loss"`         // As percentage
	TakeProfit      float64 `json:"take_profit"`       // As percentage

	// Time settings
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`

	// Strategy settings
	StrategyName string `json:"strategy_name"`
	Symbol       string `json:"symbol"`
}

// Backtest represents a backtesting engine
type Backtest struct {
	config    *BacktestConfig
	portfolio *models.Portfolio
	positions map[string]*models.Position // symbol -> position
	trades    []*models.Trade
	orders    []*models.Order
	signals   []*models.Signal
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
	// Create portfolio with initial capital
	portfolio := models.NewPortfolio("backtest", "Backtest Portfolio", config.InitialCapital, models.RiskLevelMedium)

	return &Backtest{
		config:      config,
		portfolio:   portfolio,
		positions:   make(map[string]*models.Position),
		trades:      make([]*models.Trade, 0),
		orders:      make([]*models.Order, 0),
		signals:     make([]*models.Signal, 0),
		equity:      make([]float64, 0),
		drawdown:    make([]float64, 0),
		peak:        config.InitialCapital,
		currentDate: config.StartDate,
	}
}

// AddSignal adds a trading signal to the backtest
func (b *Backtest) AddSignal(signal *models.Signal) {
	b.signals = append(b.signals, signal)
}

// SetCurrentPrice sets the current market price for the symbol
func (b *Backtest) SetCurrentPrice(price float64) {
	b.currentPrice = price
	b.updatePositions()
	b.updateEquity()
}

// SetCurrentDate sets the current date for the backtest
func (b *Backtest) SetCurrentDate(date time.Time) {
	b.currentDate = date
}

// updatePositions updates all open positions with current price
func (b *Backtest) updatePositions() {
	for _, position := range b.positions {
		if !position.IsClosed() {
			position.UpdateCurrentPrice(b.currentPrice)
		}
	}
}

// updateEquity updates the equity curve and drawdown
func (b *Backtest) updateEquity() {
	totalValue := b.portfolio.Cash
	for _, position := range b.positions {
		if !position.IsClosed() {
			totalValue += position.GetPositionValue()
		}
	}

	b.portfolio.UpdateTotalValue([]*models.Position{})
	b.portfolio.UpdatePnL([]*models.Position{})

	// Update peak and drawdown
	if totalValue > b.peak {
		b.peak = totalValue
	}

	currentDrawdown := (b.peak - totalValue) / b.peak
	b.drawdown = append(b.drawdown, currentDrawdown)
	b.equity = append(b.equity, totalValue)
}

// ProcessSignals processes all signals for the current date
func (b *Backtest) ProcessSignals() error {
	for _, signal := range b.signals {
		if signal.Timestamp.Equal(b.currentDate) || signal.Timestamp.Before(b.currentDate) {
			if err := b.processSignal(signal); err != nil {
				return fmt.Errorf("failed to process signal: %w", err)
			}
		}
	}
	return nil
}

// processSignal processes a single signal
func (b *Backtest) processSignal(signal *models.Signal) error {
	if !signal.IsActionable() {
		return nil // Skip hold signals
	}

	// Check if we already have a position for this symbol
	position, exists := b.positions[signal.Symbol]

	switch signal.Type {
	case models.SignalTypeBuy:
		if !exists || position.IsClosed() {
			// Open new long position
			return b.openPosition(signal, models.PositionSideLong)
		} else if position.IsShort() {
			// Close short position and open long
			if err := b.closePosition(position); err != nil {
				return err
			}
			return b.openPosition(signal, models.PositionSideLong)
		}

	case models.SignalTypeSell:
		if !exists || position.IsClosed() {
			// Open new short position
			return b.openPosition(signal, models.PositionSideShort)
		} else if position.IsLong() {
			// Close long position and open short
			if err := b.closePosition(position); err != nil {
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
		signal.Symbol,
		side,
		int64(positionSize),
		signal.Price,
		*signal,
	)

	// Create order
	orderSide := models.OrderSideBuy
	if side == models.PositionSideShort {
		orderSide = models.OrderSideSell
	}

	order := models.NewOrder(
		signal.Symbol,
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
	b.positions[signal.Symbol] = position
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
		position.Symbol,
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
		order.Symbol,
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
func (b *Backtest) RunBacktest() (*BacktestResult, error) {
	// Sort signals by timestamp
	sort.Slice(b.signals, func(i, j int) bool {
		return b.signals[i].Timestamp.Before(b.signals[j].Timestamp)
	})

	// Initialize equity curve
	b.equity = append(b.equity, b.config.InitialCapital)
	b.drawdown = append(b.drawdown, 0)

	// Process each signal
	for _, signal := range b.signals {
		if signal.Timestamp.Before(b.config.StartDate) || signal.Timestamp.After(b.config.EndDate) {
			continue
		}

		b.SetCurrentDate(signal.Timestamp)
		b.SetCurrentPrice(signal.Price)

		if err := b.processSignal(signal); err != nil {
			return nil, fmt.Errorf("error processing signal at %v: %w", signal.Timestamp, err)
		}

		b.updateEquity()
	}

	// Close all remaining positions at the end
	for _, position := range b.positions {
		if !position.IsClosed() {
			if err := b.closePosition(position); err != nil {
				return nil, fmt.Errorf("error closing position: %w", err)
			}
		}
	}

	return b.generateResult()
}

// generateResult generates the final backtest result
func (b *Backtest) generateResult() (*BacktestResult, error) {
	// Calculate final portfolio value
	finalValue := b.portfolio.Cash
	for _, position := range b.positions {
		if !position.IsClosed() {
			finalValue += position.GetPositionValue()
		}
	}

	// Calculate analytics
	analytics, err := models.CalculateAnalytics(b.trades, 0.02) // 2% risk-free rate
	if err != nil {
		return nil, fmt.Errorf("error calculating analytics: %w", err)
	}

	// Calculate max drawdown
	maxDrawdown := 0.0
	for _, dd := range b.drawdown {
		if dd > maxDrawdown {
			maxDrawdown = dd
		}
	}

	// Calculate Sharpe ratio (simplified)
	sharpeRatio := 0.0
	if len(b.equity) > 1 {
		returns := make([]float64, len(b.equity)-1)
		for i := 1; i < len(b.equity); i++ {
			returns[i-1] = (b.equity[i] - b.equity[i-1]) / b.equity[i-1]
		}

		// Calculate average return and volatility
		var sumReturn, sumSquaredReturn float64
		for _, r := range returns {
			sumReturn += r
			sumSquaredReturn += r * r
		}

		avgReturn := sumReturn / float64(len(returns))
		variance := (sumSquaredReturn / float64(len(returns))) - (avgReturn * avgReturn)
		volatility := variance
		if volatility > 0 {
			sharpeRatio = (avgReturn - 0.02) / volatility // 2% risk-free rate
		}
	}

	// Separate open and closed positions
	var openPositions, closedPositions []*models.Position
	for _, position := range b.positions {
		if position.IsClosed() {
			closedPositions = append(closedPositions, position)
		} else {
			openPositions = append(openPositions, position)
		}
	}

	return &BacktestResult{
		StartDate:       b.config.StartDate,
		EndDate:         b.config.EndDate,
		Duration:        b.config.EndDate.Sub(b.config.StartDate),
		TotalTrades:     b.totalTrades,
		InitialCapital:  b.config.InitialCapital,
		FinalCapital:    finalValue,
		TotalReturn:     (finalValue - b.config.InitialCapital) / b.config.InitialCapital,
		TotalPnL:        b.totalPnL,
		MaxDrawdown:     maxDrawdown,
		SharpeRatio:     sharpeRatio,
		SortinoRatio:    analytics.SortinoRatio,
		Volatility:      analytics.Volatility,
		WinRate:         float64(b.winningTrades) / float64(b.totalTrades),
		ProfitFactor:    analytics.ProfitFactor,
		AvgWin:          analytics.AvgWin,
		AvgLoss:         analytics.AvgLoss,
		LargestWin:      analytics.LargestWin,
		LargestLoss:     analytics.LargestLoss,
		OpenPositions:   openPositions,
		ClosedPositions: closedPositions,
		Trades:          b.trades,
		Orders:          b.orders,
		Analytics:       analytics,
		StrategyName:    b.config.StrategyName,
		Symbol:          b.config.Symbol,
		CreatedAt:       time.Now(),
	}, nil
}

// GetEquityCurve returns the equity curve data
func (b *Backtest) GetEquityCurve() []float64 {
	return b.equity
}

// GetDrawdownCurve returns the drawdown curve data
func (b *Backtest) GetDrawdownCurve() []float64 {
	return b.drawdown
}

// GetPositions returns all positions
func (b *Backtest) GetPositions() map[string]*models.Position {
	return b.positions
}

// GetTrades returns all trades
func (b *Backtest) GetTrades() []*models.Trade {
	return b.trades
}

// GetOrders returns all orders
func (b *Backtest) GetOrders() []*models.Order {
	return b.orders
}
