package backtest

import (
	"fmt"
	"sort"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

type BacktestModule struct {
	*models.Backtest
}

// BacktestModule creates a new backtest instance
func NewBacktestModule(backtestParameters models.BacktestParameters) (*BacktestModule, error) {
	return &BacktestModule{
		models.NewBacktest(backtestParameters),
	}, nil
}

// Run runs the backtest over the provided signals.
// Assumptions:
// - Single asset, single position at a time (no averaging in/out).
// - Position sizing: use all available capital on entry, fully exit on opposite signal.
// - Orders are executed as market orders at the signal price.
func (b *BacktestModule) Run(signals []models.Signal) (*models.Backtest, error) {
	if len(signals) == 0 {
		return nil, fmt.Errorf("cannot run backtest without signals")
	}

	// Sort signals by ascending time.
	sort.Slice(signals, func(i, j int) bool {
		return signals[i].Timestamp.Before(signals[j].Timestamp)
	})

	cash := b.Parameters.Capital
	var positionQty float64 // absolute size of the current position
	// positionDirection: 0 = flat, 1 = long, -1 = short
	positionDirection := 0
	orders := make([]models.Order, 0, len(signals))

	for _, s := range signals {
		price := s.Price

		switch s.Side {
		case models.OrderSideBuy:
			switch positionDirection {
			case 1: // already long -> do nothing
				continue
			case 0: // flat -> open long with all available cash
				if cash <= 0 {
					continue
				}

				qty := cash / price
				if qty <= 0 {
					continue
				}

				order, err := models.NewMarketOrder(price, qty, models.OrderSideBuy, b.Parameters.CommissionPtc, s.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("failed to create buy order: %w", err)
				}
				trade := order.Trades[0]
				// Pay for the position (outflow) including commission.
				cash -= trade.GetTotalValue() + trade.Commission
				positionQty = qty
				positionDirection = 1
				orders = append(orders, *order)

			case -1: // currently short -> close short and go flat
				if positionQty <= 0 {
					continue
				}

				coverOrder, err := models.NewMarketOrder(price, positionQty, models.OrderSideBuy, b.Parameters.CommissionPtc, s.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("failed to create buy-to-cover order: %w", err)
				}
				coverTrade := coverOrder.Trades[0]
				// Buying back the short reduces cash.
				cash -= coverTrade.GetTotalValue() + coverTrade.Commission
				positionQty = 0
				positionDirection = 0
				orders = append(orders, *coverOrder)
			}

		case models.OrderSideSell:
			switch positionDirection {
			case -1: // already short -> do nothing
				continue
			case 0: // flat -> open short with all available cash
				if cash <= 0 {
					continue
				}

				qty := cash / price
				if qty <= 0 {
					continue
				}

				order, err := models.NewMarketOrder(price, qty, models.OrderSideSell, b.Parameters.CommissionPtc, s.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("failed to create short open order: %w", err)
				}
				trade := order.Trades[0]
				// Opening a short: we receive net proceeds.
				cash += trade.GetNetValue()
				positionQty = qty
				positionDirection = -1
				orders = append(orders, *order)

			case 1: // currently long -> close long and go flat
				if positionQty <= 0 {
					continue
				}

				closeOrder, err := models.NewMarketOrder(price, positionQty, models.OrderSideSell, b.Parameters.CommissionPtc, s.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("failed to create sell-to-close order: %w", err)
				}
				closeTrade := closeOrder.Trades[0]
				// Selling long: we receive net proceeds.
				cash += closeTrade.GetNetValue()
				positionQty = 0
				positionDirection = 0
				orders = append(orders, *closeOrder)
			}
		default:
			// Unknown side, ignore.
		}
	}

	// Persist results on the underlying backtest model.
	b.Signals = signals
	b.Candlesticks = nil
	b.Orders = orders

	return b.Backtest, nil
}
