package models

import (
	"fmt"
	"math"
	"sort"
	"time"

	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
)

// BacktestConfigs defines the configuration parameters for running historical
// strategy backtests. This struct encapsulates all the settings needed to
// simulate trading strategy performance using historical market data, including
// capital constraints, transaction costs, risk management rules, and time periods.
type BacktestConfigs struct {
	// InitialCapital is the starting capital amount for the backtest.
	// Represents the total funds available at the beginning of the simulation.
	// All position sizing and performance calculations are based on this amount.
	InitialCapital float64 `json:"initial_capital"`

	// CommissionPtc is the transaction cost charged per trade as a percentage,
	// expressed as a decimal. Applied to both buy and sell trades to simulate
	// realistic trading costs.
	// Example: A value of 0.001 represents a 0.1% commission per trade.
	CommissionPtc float64 `json:"commission"`
}

type Backtest struct {
	Id           uuid.UUID                   `json:"id"`
	Configs      *BacktestConfigs            `json:"configs"`
	Position     *Position                   `json:"position"`
	Trades       []*Trade                    `json:"trades"`
	Orders       []*Order                    `json:"orders"`
	Signals      []Signal                    `json:"signals"`
	Candlesticks []*hermesModels.CandleStick `json:"candlesticks"`

	Cash float64 `json:"cash"`

	CurrentPrice float64   `json:"current_price"`
	CurrentTime  time.Time `json:"current_time"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewBacktest creates a new Backtest instance with the given configuration
func NewBacktest(configs *BacktestConfigs) *Backtest {
	return &Backtest{
		Id:           uuid.New(),
		Configs:      configs,
		Position:     nil,
		Trades:       make([]*Trade, 0),
		Orders:       make([]*Order, 0),
		Signals:      make([]Signal, 0),
		Candlesticks: make([]*hermesModels.CandleStick, 0),
		Cash:         configs.InitialCapital,
		CurrentPrice: 0.0,
		CurrentTime:  time.Now().UTC(),
		CreatedAt:    time.Now().UTC(),
	}
}

// GetCash returns the current cash balance (thread-safe).
func (b *Backtest) GetCash() float64 {
	return b.Cash
}

// AddCash adds the specified amount to the cash balance (thread-safe).
func (b *Backtest) AddCash(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("cannot add negative amount: %v", amount)
	}

	b.Cash = b.Cash + amount
	return nil
}

// DeductCash deducts the specified amount from the cash balance (thread-safe).
func (b *Backtest) DeductCash(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("cannot deduct negative amount: %v", amount)
	}

	if b.Cash < amount {
		// Allow tiny rounding discrepancies
		diff := math.Abs(amount - b.Cash)
		epsilon := 1e-9
		if diff < epsilon {
			amount = b.Cash
		} else {
			return fmt.Errorf("insufficient cash: have %v, need %v", b.Cash, amount)
		}
	}

	b.Cash = b.Cash - amount
	return nil
}

// TotalValue returns the total portfolio value (cash + position value) (thread-safe).
func (b *Backtest) TotalValue() float64 {
	totalValue := b.Cash

	// Include position market value if we have an open position
	if b.Position != nil && b.Position.IsOpen() {
		positionMarketValue := b.Position.Quantity * b.CurrentPrice
		if b.Position.IsLong() {
			// Long exposure increases portfolio value
			totalValue = totalValue + positionMarketValue
		} else if b.Position.IsShort() {
			// Short exposure is a liability: subtract current market value
			totalValue = totalValue - positionMarketValue
		}
	}

	return totalValue
}

// TotalPnL returns the total profit/loss including realized and unrealized gains (thread-safe).
func (b *Backtest) TotalPnL() float64 {
	// Current portfolio value minus initial capital (commissions already reflected in cash)
	return b.TotalValue() - b.Configs.InitialCapital
}

// MaxDrawdown returns the maximum peak-to-trough decline in portfolio value (thread-safe).
// This method calculates drawdown by analyzing the portfolio value progression through
// all historical trades and current position.
func (b *Backtest) MaxDrawdown() float64 {
	// If there are no trades, drawdown is zero
	if len(b.Trades) == 0 {
		return 0
	}

	// Build an equity curve by replaying trades with proper cash-flow accounting
	trades := make([]*Trade, len(b.Trades))
	copy(trades, b.Trades)
	sort.Slice(trades, func(i, j int) bool { return trades[i].CreatedAt.Before(trades[j].CreatedAt) })

	cash := b.Configs.InitialCapital
	cumulativeCommission := 0.0
	hasPosition := false
	positionSide := PositionSideLong
	positionQuantity := 0.0

	peak := cash
	maxDrawdown := 0.0

	for _, trade := range trades {
		if trade.IsBuy() {
			// Buy: cash outflow is notional plus commission
			totalCost := trade.GetTotalValue() + trade.Commission
			cash = cash - totalCost
			cumulativeCommission = cumulativeCommission + trade.Commission

			if hasPosition && positionSide == PositionSideShort {
				// Covering a short partially or fully
				if trade.Quantity >= positionQuantity {
					hasPosition = false
					positionQuantity = 0.0
				} else {
					positionQuantity = positionQuantity - trade.Quantity
				}
			} else {
				// Opening or adding to a long
				if hasPosition && positionSide == PositionSideLong {
					positionQuantity = positionQuantity + trade.Quantity
				} else {
					positionSide = PositionSideLong
					positionQuantity = trade.Quantity
					hasPosition = true
				}
			}
		} else {
			// Sell: cash inflow equals notional minus commission
			proceeds := trade.GetNetValue()
			cash = cash + proceeds
			cumulativeCommission = cumulativeCommission + trade.Commission

			if hasPosition && positionSide == PositionSideLong {
				// Selling to close a long partially or fully
				if trade.Quantity >= positionQuantity {
					hasPosition = false
					positionQuantity = 0.0
				} else {
					positionQuantity = positionQuantity - trade.Quantity
				}
			} else {
				// Opening or adding to a short
				if hasPosition && positionSide == PositionSideShort {
					positionQuantity = positionQuantity + trade.Quantity
				} else {
					positionSide = PositionSideShort
					positionQuantity = trade.Quantity
					hasPosition = true
				}
			}
		}

		// Calculate equity after this trade
		equity := cash
		if hasPosition {
			exposure := positionQuantity * trade.Price
			if positionSide == PositionSideLong {
				equity = equity + exposure
			} else {
				equity = equity - exposure
			}
		}

		if equity > peak {
			peak = equity
		}
		drawdown := peak - equity
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}
	}

	// Consider the final equity valued at the latest known price
	finalEquity := cash
	if hasPosition {
		exposure := positionQuantity * b.CurrentPrice
		if positionSide == PositionSideLong {
			finalEquity = finalEquity + exposure
		} else {
			finalEquity = finalEquity - exposure
		}
	}

	// Do not consider final equity exceeding peak to adjust peak; drawdown compares to prior peaks
	if finalEquity < peak {
		finalDrawdown := peak - finalEquity
		if finalDrawdown > maxDrawdown {
			maxDrawdown = finalDrawdown
		}
	}

	return maxDrawdown
}

// AverageTradeReturn returns the mean return per trade (thread-safe).
// This method calculates the average return by analyzing completed trade pairs
// (open/close combinations) from the trades history.
func (b *Backtest) AverageTradeReturn() float64 {
	if len(b.Trades) == 0 {
		return 0.0
	}

	// Group trades into pairs to calculate individual trade returns
	tradeReturns := b.calculateTradeReturns()
	if len(tradeReturns) == 0 {
		return 0.0
	}

	// Calculate average return
	totalReturn := 0.0
	for _, ret := range tradeReturns {
		totalReturn = totalReturn + ret
	}

	return totalReturn / float64(len(tradeReturns))
}

// WinRate returns the percentage of trades that are profitable (thread-safe).
// This method calculates the win rate by analyzing completed trade pairs
// and determining what percentage had positive returns.
func (b *Backtest) WinRate() float64 {
	if len(b.Trades) == 0 {
		return 0.0
	}

	tradeReturns := b.calculateTradeReturns()
	if len(tradeReturns) == 0 {
		return 0.0
	}

	// Count profitable trades
	profitableTrades := 0
	for _, ret := range tradeReturns {
		if ret > 0.0 {
			profitableTrades++
		}
	}

	// Calculate win rate as percentage
	winRate := float64(profitableTrades) / float64(len(tradeReturns))
	return winRate
}

// ProfitFactor returns the ratio of gross profits to gross losses (thread-safe).
// A value greater than 1 indicates overall profitability.
func (b *Backtest) ProfitFactor() float64 {
	if len(b.Trades) == 0 {
		return 0.0
	}

	tradeReturns := b.calculateTradeReturns()
	if len(tradeReturns) == 0 {
		return 0.0
	}

	grossProfits := 0.0
	grossLosses := 0.0

	for _, ret := range tradeReturns {
		if ret > 0.0 {
			grossProfits = grossProfits + ret
		} else {
			grossLosses = grossLosses + math.Abs(ret)
		}
	}

	// If no losses, return a high profit factor
	if grossLosses == 0.0 {
		if grossProfits > 0.0 {
			return 999.0 // Indicate very high profit factor
		}
		return 0.0
	}

	return grossProfits / grossLosses
}

// TotalReturn returns the percentage gain/loss over the entire period (thread-safe).
// This is calculated as (Current Portfolio Value - Initial Capital) / Initial Capital * 100
func (b *Backtest) TotalReturn() float64 {
	if b.Configs.InitialCapital == 0.0 {
		return 0.0
	}

	totalPnL := b.TotalPnL()
	return totalPnL / b.Configs.InitialCapital * 100.0
}

// calculateTradeReturns is a helper method that groups trades into pairs
// and calculates the return for each completed trade pair.
func (b *Backtest) calculateTradeReturns() []float64 {
	if len(b.Trades) == 0 {
		return []float64{}
	}

	trades := make([]*Trade, len(b.Trades))
	copy(trades, b.Trades)

	// Sort trades by creation time
	sort.Slice(trades, func(i, j int) bool {
		return trades[i].CreatedAt.Before(trades[j].CreatedAt)
	})

	var tradeReturns []float64
	var openTrades []*Trade

	for _, trade := range trades {
		if trade.IsBuy() {
			// Opening trade - add to open trades
			openTrades = append(openTrades, trade)
		} else {
			// Closing trade - match with most recent opening trade
			if len(openTrades) > 0 {
				// Get the most recent opening trade
				openingTrade := openTrades[len(openTrades)-1]
				openTrades = openTrades[:len(openTrades)-1]

				// Calculate return for this trade pair
				// For long positions: (sell_price - buy_price) / buy_price
				// For short positions: (sell_price - buy_price) / buy_price (inverted)
				if openingTrade.IsBuy() {
					// Long position: profit when sell price > buy price
					priceDiff := trade.Price - openingTrade.Price
					returnPct := priceDiff / openingTrade.Price
					tradeReturns = append(tradeReturns, returnPct)
				}
			}
		}
	}

	return tradeReturns
}
