package backtest

import (
	"fmt"
	"sort"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

// BacktestModule orchestrates a single backtest simulation run. It owns a
// Backtest state object and exposes a Run method that simulates executing a
// strategy's signals against configured capital, commission, and slippage.
type BacktestModule struct {
	*models.Backtest
}

// NewBacktestModule creates a new BacktestModule with the given parameters.
// The initial cash balance is set to BacktestParameters.Capital.
func NewBacktestModule(backtestParameters models.BacktestParameters) (*BacktestModule, error) {
	return &BacktestModule{
		models.NewBacktest(backtestParameters),
	}, nil
}

// Run simulates trading the provided signals sequentially against the configured
// capital, commission rate, and slippage. It implements a simple long-only strategy:
//
//   - Signals are sorted and processed in chronological order.
//   - BUY: If no open position exists and cash is available, the full cash balance
//     is deployed into a long position. The fill price incorporates slippage:
//     fillPrice = signalPrice × (1 + slippage).
//   - SELL: If a long position is open, it is closed at the signal price with
//     slippage applied in the opposite direction:
//     fillPrice = signalPrice × (1 − slippage).
//   - Consecutive signals of the same direction are skipped (no pyramiding).
//
// After processing all signals any remaining open position is recorded without a
// closing order (unrealized). Performance metrics are then computed from all
// closed positions and attached to the returned Backtest.
func (bm *BacktestModule) Run(signals []models.Signal) (*models.Backtest, error) {
	// Work on a copy so the original slice is not mutated.
	sorted := make([]models.Signal, len(signals))
	copy(sorted, signals)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	cash := bm.Parameters.Capital
	var openPosition *models.Position
	positions := make([]models.Position, 0)
	orders := make([]models.Order, 0)

	for _, signal := range sorted {
		switch signal.Side {

		case models.OrderSideBuy:
			if openPosition != nil || cash <= 0 {
				// Already in a position or no capital left – skip.
				continue
			}

			// Apply slippage: buys fill slightly above the signal price.
			fillPrice := signal.Price * (1 + bm.Parameters.Slippage)

			// Determine the fraction of current cash to deploy on this trade.
			// A RiskPerTrade of 0 or any value outside (0, 1] defaults to all-in.
			riskFraction := bm.Parameters.RiskPerTrade
			if riskFraction <= 0 || riskFraction > 1 {
				riskFraction = 1.0
			}
			capitalToRisk := cash * riskFraction

			// Compute quantity so that exactly capitalToRisk is deployed, factoring
			// in the entry commission so we do not overspend:
			//   total_cost = qty × fillPrice × (1 + commissionPtc) = capitalToRisk
			//   qty = capitalToRisk / (fillPrice × (1 + commissionPtc))
			quantity := capitalToRisk / (fillPrice * (1 + bm.Parameters.CommissionPtc))

			order, err := models.NewMarketOrder(
				fillPrice, quantity,
				models.OrderSideBuy, bm.Parameters.CommissionPtc,
				signal.Timestamp,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to place buy order at %v: %w", signal.Timestamp, err)
			}
			orders = append(orders, *order)

			// Deduct cost (qty × fillPrice) + commission from cash.
			commission := quantity * fillPrice * bm.Parameters.CommissionPtc
			cash -= quantity*fillPrice + commission

			openPosition = &models.Position{
				Id:         uuid.New(),
				EntryOrder: *order,
				OpenedAt:   signal.Timestamp,
			}

		case models.OrderSideSell:
			if openPosition == nil {
				// No open position to close – skip.
				continue
			}

			// Apply slippage: sells fill slightly below the signal price.
			fillPrice := signal.Price * (1 - bm.Parameters.Slippage)
			entryQty := openPosition.EntryOrder.Quantity

			// Negative quantity follows the signed convention used by the Order/Trade
			// models (Trade.IsSell() checks for quantity < 0).
			order, err := models.NewMarketOrder(
				fillPrice, -entryQty,
				models.OrderSideSell, bm.Parameters.CommissionPtc,
				signal.Timestamp,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to place sell order at %v: %w", signal.Timestamp, err)
			}
			orders = append(orders, *order)

			// Net exit proceeds = qty × fillPrice − exit commission.
			exitCommission := entryQty * fillPrice * bm.Parameters.CommissionPtc
			netProceeds := entryQty*fillPrice - exitCommission
			cash += netProceeds

			// Realised P&L = net exit proceeds − total entry cost.
			entryFillPrice := openPosition.EntryOrder.Price
			entryCommission := entryQty * entryFillPrice * bm.Parameters.CommissionPtc
			entryCost := entryQty*entryFillPrice + entryCommission

			pnl := netProceeds - entryCost
			var pnlPct float64
			if entryCost > 0 {
				pnlPct = (pnl / entryCost) * 100
			}

			closedAt := signal.Timestamp
			openPosition.ExitOrder = order
			openPosition.PnL = pnl
			openPosition.PnLPct = pnlPct
			openPosition.ClosedAt = &closedAt

			positions = append(positions, *openPosition)
			openPosition = nil
		}
	}

	// Record any position that never received a closing signal (unrealized P&L).
	// It is excluded from metrics calculations.
	if openPosition != nil {
		positions = append(positions, *openPosition)
	}

	bm.Backtest.Cash = cash
	bm.Backtest.Signals = sorted
	bm.Backtest.Orders = orders
	bm.Backtest.Positions = positions

	return bm.Backtest, nil
}
