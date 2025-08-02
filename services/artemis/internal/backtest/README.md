# Backtesting Engine

A comprehensive backtesting engine for trading strategies that simulates historical trading performance with realistic market conditions.

## Features

- **Realistic Market Simulation**: Includes slippage, commission, and market impact
- **Risk Management**: Position sizing, stop-loss, and take-profit controls
- **Performance Analytics**: Comprehensive metrics including Sharpe ratio, drawdown, and win rate
- **Multi-Asset Support**: Test strategies across multiple symbols
- **Detailed Reporting**: Complete trade history and position tracking
- **Flexible Configuration**: Customizable parameters for different trading styles

## Core Components

### BacktestConfig

Configuration structure for backtest parameters:

```go
type BacktestConfig struct {
    InitialCapital   float64   // Starting capital
    Commission       float64   // Commission as percentage (e.g., 0.1 for 0.1%)
    Slippage         float64   // Slippage as percentage
    MaxPositionSize  float64   // Max position size as percentage of capital
    StopLoss         float64   // Stop loss as percentage
    TakeProfit       float64   // Take profit as percentage
    StartDate        time.Time // Backtest start date
    EndDate          time.Time // Backtest end date
    StrategyName     string    // Strategy identifier
    Symbol           string    // Trading symbol
}
```

### Backtest

Main backtesting engine that processes signals and generates results:

```go
type Backtest struct {
    config     *BacktestConfig
    portfolio  *models.Portfolio
    positions  map[string]*models.Position
    trades     []*models.Trade
    orders     []*models.Order
    signals    []*models.Signal
    equity     []float64 // Portfolio value over time
    drawdown   []float64 // Drawdown over time
    // ... other fields
}
```

### BacktestResult

Comprehensive results from a backtest run:

```go
type BacktestResult struct {
    // Basic information
    StartDate    time.Time
    EndDate      time.Time
    Duration     time.Duration
    TotalTrades  int
    
    // Performance metrics
    InitialCapital float64
    FinalCapital   float64
    TotalReturn    float64
    TotalPnL       float64
    
    // Risk metrics
    MaxDrawdown    float64
    SharpeRatio    float64
    SortinoRatio   float64
    Volatility     float64
    
    // Trade statistics
    WinRate        float64
    ProfitFactor   float64
    AvgWin         float64
    AvgLoss        float64
    LargestWin     float64
    LargestLoss    float64
    
    // Position tracking
    OpenPositions  []*models.Position
    ClosedPositions []*models.Position
    
    // Trade history
    Trades         []*models.Trade
    Orders         []*models.Order
    
    // Analytics
    Analytics      *models.Analytics
    
    // Metadata
    StrategyName   string
    Symbol         string
    CreatedAt      time.Time
}
```

## Usage

### Basic Backtest

```go
// Create configuration
config := &BacktestConfig{
    InitialCapital:  10000,
    Commission:      0.1,
    Slippage:        0.05,
    MaxPositionSize: 10,
    StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
    EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
    StrategyName:    "My Strategy",
    Symbol:          "BTC/USD",
}

// Create backtest instance
backtest := NewBacktest(config)

// Add trading signals
signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
signal.Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
backtest.AddSignal(signal)

// Run backtest
result, err := backtest.RunBacktest()
if err != nil {
    log.Fatal(err)
}

// Access results
fmt.Printf("Total Return: %.2f%%\n", result.TotalReturn*100)
fmt.Printf("Sharpe Ratio: %.2f\n", result.SharpeRatio)
fmt.Printf("Max Drawdown: %.2f%%\n", result.MaxDrawdown*100)
```

### Multi-Asset Backtest

```go
// Add signals for different symbols
signals := []*models.Signal{
    models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
    models.NewSignal("strategy1", "ETH/USD", models.SignalTypeBuy, 3000),
    models.NewSignal("strategy1", "AAPL", models.SignalTypeBuy, 150),
}

for _, signal := range signals {
    backtest.AddSignal(signal)
}

result, err := backtest.RunBacktest()
```

### Accessing Detailed Data

```go
// Get equity curve
equityCurve := backtest.GetEquityCurve()

// Get drawdown curve
drawdownCurve := backtest.GetDrawdownCurve()

// Get all positions
positions := backtest.GetPositions()

// Get all trades
trades := backtest.GetTrades()

// Get all orders
orders := backtest.GetOrders()
```

## Algorithm

The backtesting engine follows this algorithm:

1. **Initialization**: Create portfolio with initial capital
2. **Signal Processing**: Sort signals by timestamp and process chronologically
3. **Position Management**: 
   - Open positions for buy signals
   - Close existing positions for sell signals
   - Handle position switching (long to short, short to long)
4. **Trade Execution**: 
   - Apply slippage based on order side
   - Calculate and apply commission
   - Update portfolio cash and positions
5. **Risk Management**: 
   - Check position size limits
   - Validate capital requirements
   - Track drawdown and peak values
6. **Analytics Calculation**: 
   - Calculate performance metrics
   - Generate comprehensive analytics
   - Separate open and closed positions

## Performance Metrics

The engine calculates comprehensive performance metrics:

### Return Metrics
- **Total Return**: Percentage return over the period
- **Total PnL**: Absolute profit/loss in currency units
- **Final Capital**: Portfolio value at end of backtest

### Risk Metrics
- **Max Drawdown**: Maximum peak-to-trough decline
- **Sharpe Ratio**: Risk-adjusted return measure
- **Sortino Ratio**: Downside risk-adjusted return
- **Volatility**: Standard deviation of returns

### Trade Statistics
- **Win Rate**: Percentage of profitable trades
- **Profit Factor**: Ratio of gross profits to gross losses
- **Average Win/Loss**: Average profit and loss per trade
- **Largest Win/Loss**: Best and worst individual trades

## Configuration Options

### Risk Management
- `MaxPositionSize`: Maximum position size as percentage of capital
- `StopLoss`: Stop loss percentage (future implementation)
- `TakeProfit`: Take profit percentage (future implementation)

### Market Conditions
- `Commission`: Trading fees as percentage
- `Slippage`: Market impact as percentage
- `InitialCapital`: Starting portfolio value

### Time Settings
- `StartDate`: Backtest start date
- `EndDate`: Backtest end date

## Testing

Run the comprehensive test suite:

```bash
go test ./internal/backtest -v
```

The test suite covers:
- Basic backtest functionality
- Signal processing
- Position management
- Trade execution
- Risk management
- Performance calculation
- Error handling

## Examples

See `example.go` for complete usage examples:

- `ExampleBacktest()`: Basic single-asset backtest
- `ExampleBacktestWithMultipleSymbols()`: Multi-asset strategy
- `ExampleBacktestWithRiskManagement()`: Conservative risk settings

## Integration

The backtesting engine integrates with the existing models:

- **Signals**: Uses `models.Signal` for trading signals
- **Orders**: Creates `models.Order` for each trade
- **Trades**: Generates `models.Trade` for execution records
- **Positions**: Manages `models.Position` for open positions
- **Portfolio**: Uses `models.Portfolio` for capital management
- **Analytics**: Leverages `models.Analytics` for performance metrics

## Future Enhancements

- **Stop Loss/Take Profit**: Automatic position closing based on price levels
- **Advanced Risk Management**: Position correlation, portfolio heat maps
- **Market Data Integration**: Real historical price data
- **Strategy Optimization**: Parameter optimization and walk-forward analysis
- **Performance Attribution**: Factor analysis and strategy decomposition
- **Real-time Backtesting**: Live strategy testing with market data feeds 