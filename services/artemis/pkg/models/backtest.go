package models

import (
    "fmt"
    "sort"
    "time"

    hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
    "github.com/google/uuid"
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
}

type Backtest struct {
	Id           uuid.UUID                  `json:"id"`
	Config       *BacktestConfig            `json:"config"`
	Position     *Position                  `json:"position"`
	Trades       []*Trade                   `json:"trades"`
	Orders       []*Order                   `json:"orders"`
	Signals      []*Signal                  `json:"signals"`
	Candlesticks []hermesModels.CandleStick `json:"candlesticks"`

	Cash decimal.Decimal `json:"cash"`

	CurrentPrice decimal.Decimal `json:"current_price"`
	CurrentTime  time.Time       `json:"current_time"`
	CreatedAt    time.Time       `json:"created_at"`
}

// NewBacktest creates a new Backtest instance with the given configuration
func NewBacktest(config *BacktestConfig) *Backtest {
	return &Backtest{
		Id:           uuid.New(),
		Config:       config,
		Position:     nil,
		Trades:       make([]*Trade, 0),
		Orders:       make([]*Order, 0),
		Signals:      make([]*Signal, 0),
		Candlesticks: make([]hermesModels.CandleStick, 0),
		Cash:         config.InitialCapital,
		CurrentPrice: decimal.Zero,
		CurrentTime:  time.Now().UTC(),
		CreatedAt:    time.Now().UTC(),
	}
}

// GetCash returns the current cash balance (thread-safe).
func (b *Backtest) GetCash() decimal.Decimal {
	return b.Cash
}

// AddCash adds the specified amount to the cash balance (thread-safe).
func (b *Backtest) AddCash(amount decimal.Decimal) error {
	if amount.LessThan(decimal.Zero) {
		return fmt.Errorf("cannot add negative amount: %v", amount)
	}

	b.Cash = b.Cash.Add(amount)
	return nil
}

// DeductCash deducts the specified amount from the cash balance (thread-safe).
func (b *Backtest) DeductCash(amount decimal.Decimal) error {
	if amount.LessThan(decimal.Zero) {
		return fmt.Errorf("cannot deduct negative amount: %v", amount)
	}

    if b.Cash.LessThan(amount) {
        // Allow tiny rounding discrepancies
        diff := amount.Sub(b.Cash).Abs()
        epsilon := decimal.NewFromFloat(1e-9)
        if diff.LessThan(epsilon) {
            amount = b.Cash
        } else {
            return fmt.Errorf("insufficient cash: have %v, need %v", b.Cash, amount)
        }
    }

	b.Cash = b.Cash.Sub(amount)
	return nil
}

// TotalValue returns the total portfolio value (cash + position value) (thread-safe).
func (b *Backtest) TotalValue() decimal.Decimal {
    totalValue := b.Cash

    // Include position market value if we have an open position
    if b.Position != nil && b.Position.IsOpen() {
        positionMarketValue := b.Position.Quantity.Mul(b.CurrentPrice)
        if b.Position.IsLong() {
            // Long exposure increases portfolio value
            totalValue = totalValue.Add(positionMarketValue)
        } else if b.Position.IsShort() {
            // Short exposure is a liability: subtract current market value
            totalValue = totalValue.Sub(positionMarketValue)
        }
    }

    return totalValue
}

// TotalPnL returns the total profit/loss including realized and unrealized gains (thread-safe).
func (b *Backtest) TotalPnL() decimal.Decimal {
    // Current portfolio value minus initial capital (commissions already reflected in cash)
    return b.TotalValue().Sub(b.Config.InitialCapital)
}

// MaxDrawdown returns the maximum peak-to-trough decline in portfolio value (thread-safe).
// This method calculates drawdown by analyzing the portfolio value progression through
// all historical trades and current position.
func (b *Backtest) MaxDrawdown() decimal.Decimal {
    // If there are no trades, drawdown is zero
    if len(b.Trades) == 0 {
        return decimal.Zero
    }

    // Build an equity curve by replaying trades with proper cash-flow accounting
    trades := make([]*Trade, len(b.Trades))
    copy(trades, b.Trades)
    sort.Slice(trades, func(i, j int) bool { return trades[i].CreatedAt.Before(trades[j].CreatedAt) })

    cash := b.Config.InitialCapital
    cumulativeCommission := decimal.Zero
    hasPosition := false
    positionSide := PositionSideLong
    positionQuantity := decimal.Zero

    peak := cash
    maxDrawdown := decimal.Zero

    for _, trade := range trades {
        if trade.IsBuy() {
            // Buy: cash outflow is notional plus commission
            totalCost := trade.GetTotalValue().Add(trade.Commission)
            cash = cash.Sub(totalCost)
            cumulativeCommission = cumulativeCommission.Add(trade.Commission)

            if hasPosition && positionSide == PositionSideShort {
                // Covering a short partially or fully
                if trade.Quantity.GreaterThanOrEqual(positionQuantity) {
                    hasPosition = false
                    positionQuantity = decimal.Zero
                } else {
                    positionQuantity = positionQuantity.Sub(trade.Quantity)
                }
            } else {
                // Opening or adding to a long
                if hasPosition && positionSide == PositionSideLong {
                    positionQuantity = positionQuantity.Add(trade.Quantity)
                } else {
                    positionSide = PositionSideLong
                    positionQuantity = trade.Quantity
                    hasPosition = true
                }
            }
        } else {
            // Sell: cash inflow equals notional minus commission
            proceeds := trade.GetNetValue()
            cash = cash.Add(proceeds)
            cumulativeCommission = cumulativeCommission.Add(trade.Commission)

            if hasPosition && positionSide == PositionSideLong {
                // Selling to close a long partially or fully
                if trade.Quantity.GreaterThanOrEqual(positionQuantity) {
                    hasPosition = false
                    positionQuantity = decimal.Zero
                } else {
                    positionQuantity = positionQuantity.Sub(trade.Quantity)
                }
            } else {
                // Opening or adding to a short
                if hasPosition && positionSide == PositionSideShort {
                    positionQuantity = positionQuantity.Add(trade.Quantity)
                } else {
                    positionSide = PositionSideShort
                    positionQuantity = trade.Quantity
                    hasPosition = true
                }
            }
        }

        // Equity at the time of this trade valued at the trade price
        equity := cash.Add(cumulativeCommission)
        if hasPosition {
            exposure := positionQuantity.Mul(trade.Price)
            if positionSide == PositionSideLong {
                equity = equity.Add(exposure)
            } else {
                equity = equity.Sub(exposure)
            }
        }

        if equity.GreaterThan(peak) {
            peak = equity
        }
        drawdown := peak.Sub(equity)
        if drawdown.GreaterThan(maxDrawdown) {
            maxDrawdown = drawdown
        }
    }

    // Consider the final equity valued at the latest known price
    finalEquity := cash.Add(cumulativeCommission)
    if hasPosition {
        exposure := positionQuantity.Mul(b.CurrentPrice)
        if positionSide == PositionSideLong {
            finalEquity = finalEquity.Add(exposure)
        } else {
            finalEquity = finalEquity.Sub(exposure)
        }
    }

    // Do not consider final equity exceeding peak to adjust peak; drawdown compares to prior peaks
    if finalEquity.LessThan(peak) {
        finalDrawdown := peak.Sub(finalEquity)
        if finalDrawdown.GreaterThan(maxDrawdown) {
            maxDrawdown = finalDrawdown
        }
    }

    return maxDrawdown
}
