package backtest

import (
	"fmt"
	"sort"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// BacktestModule orchestrates a single backtest simulation run. It owns a
// Backtest state object and exposes a Run method that simulates executing a
// strategy's signals against configured capital, commission, and slippage.
//
// Engine behavior is gated on two parameters from BacktestParameters:
//
//   - AllowShorts: when true, SELL while flat opens a short position;
//     when false the engine is long-only and SELL while flat is a no-op.
//   - ReverseOnOpposite: when true, an opposite-direction signal closes the
//     current position AND immediately opens a new one in the opposite
//     direction at the same timestamp ("always-in-market"); when false the
//     engine closes and sits flat until the next signal. Has no effect when
//     AllowShorts is false (the engine will never open a short to reverse
//     into).
//
// Sizing: each entry deploys cash * RiskPerTrade (clamped to (0, 1]) such
// that, *after* paying entry commission, the gross notional fills exactly
// the risk budget:
//
//	qty = capitalToRisk / (fillPrice * (1 + commissionPtc))
//
// For shorts the same formula applies; the entry "cost" is the commission
// only — the proceeds of the asset sale are credited to cash, and an equal
// notional is implicitly held as collateral against the short. The engine
// does not model margin requirements, borrow fees, or interest.
//
// PnL accounting:
//
//	long:  PnL = (exitPrice − entryPrice) * qty − entryCommission − exitCommission
//	short: PnL = (entryPrice − exitPrice) * qty − entryCommission − exitCommission
//
// PnLPct is PnL divided by the absolute entry notional (qty × entryPrice),
// expressed as a percentage. Using gross notional (rather than commission-
// inclusive cost) keeps the metric consistent across long and short.
//
// Slippage is always adverse to the trader:
//
//	long  open  → price * (1 + slippage)
//	long  close → price * (1 − slippage)
//	short open  → price * (1 − slippage)
//	short close → price * (1 + slippage)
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

// state is the mutable simulation state threaded through Run. Keeping it in
// a struct (rather than a bag of locals) means open/close helpers can mutate
// orders/positions/cash without juggling pointer parameters.
//
// Order/Position/Trade IDs are stamped here as monotonically-increasing
// int32 sequences (1, 2, 3, ...). They are unique within one Backtest, not
// globally — replacing per-entity uuid.New() with a counter is the single
// biggest allocation win on the hot path.
type state struct {
	cash         float64
	open         *models.Position
	orders       []models.Order
	positions    []models.Position
	nextOrderId  int32
	nextPosId    int32
	nextTradeId  int32
}

// nextOrderID returns the next sequential order id (starts at 1).
func (s *state) nextOrderID() int32 { s.nextOrderId++; return s.nextOrderId }

// nextPositionID returns the next sequential position id (starts at 1).
func (s *state) nextPositionID() int32 { s.nextPosId++; return s.nextPosId }

// nextTradeID returns the next sequential trade id (starts at 1).
func (s *state) nextTradeID() int32 { s.nextTradeId++; return s.nextTradeId }

// Run simulates trading the provided signals chronologically.
func (bm *BacktestModule) Run(signals []models.Signal) (*models.Backtest, error) {
	sorted := make([]models.Signal, len(signals))
	copy(sorted, signals)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	st := &state{
		cash:      bm.Parameters.Capital,
		orders:    make([]models.Order, 0, 2*len(sorted)),
		positions: make([]models.Position, 0, len(sorted)),
	}

	for _, signal := range sorted {
		if err := bm.handleSignal(st, signal); err != nil {
			return nil, err
		}
	}

	// Carry forward any still-open position into the result without a
	// closing order. It is excluded from realized metrics.
	if st.open != nil {
		st.positions = append(st.positions, *st.open)
	}

	bm.Backtest.Cash = st.cash
	bm.Backtest.Signals = sorted
	bm.Backtest.Orders = st.orders
	bm.Backtest.Positions = st.positions
	return bm.Backtest, nil
}

// handleSignal dispatches a single signal based on current state and the
// AllowShorts / ReverseOnOpposite parameters. The decision matrix:
//
//	state    signal  AllowShorts=false               AllowShorts=true
//	flat     BUY     open long                        open long
//	flat     SELL    no-op                            open short
//	long     BUY     no-op (no pyramid)               no-op
//	long     SELL    close long                       close long [+ open short if ROO]
//	short    BUY     —                                close short [+ open long if ROO]
//	short    SELL    —                                no-op (no pyramid)
//
// "—" is unreachable when AllowShorts=false: the engine never opens a short
// in that mode, so st.open is never short.
func (bm *BacktestModule) handleSignal(st *state, signal models.Signal) error {
	switch signal.Side {
	case models.OrderSideBuy:
		if st.open == nil {
			return bm.openPosition(st, signal, models.OrderSideBuy)
		}
		if st.open.IsShort() {
			if err := bm.closePosition(st, signal); err != nil {
				return err
			}
			if bm.Parameters.ReverseOnOpposite {
				return bm.openPosition(st, signal, models.OrderSideBuy)
			}
		}
		// BUY while long → ignore (no pyramiding).
		return nil

	case models.OrderSideSell:
		if st.open == nil {
			if bm.Parameters.AllowShorts {
				return bm.openPosition(st, signal, models.OrderSideSell)
			}
			// Long-only: SELL while flat is a no-op.
			return nil
		}
		if st.open.IsLong() {
			if err := bm.closePosition(st, signal); err != nil {
				return err
			}
			if bm.Parameters.ReverseOnOpposite && bm.Parameters.AllowShorts {
				return bm.openPosition(st, signal, models.OrderSideSell)
			}
		}
		// SELL while short → ignore (no pyramiding).
		return nil
	}
	return nil
}

// openPosition deploys risk-fraction of available cash into a new position
// of the given side. If cash is non-positive, the signal is silently
// skipped (matches the legacy behaviour and lets a backtest survive a wipe).
func (bm *BacktestModule) openPosition(st *state, signal models.Signal, side models.OrderSide) error {
	if st.cash <= 0 {
		return nil
	}

	fillPrice := applyEntrySlippage(signal.Price, side, bm.Parameters.Slippage)

	riskFraction := bm.Parameters.RiskPerTrade
	if riskFraction <= 0 || riskFraction > 1 {
		riskFraction = 1.0
	}
	capitalToRisk := st.cash * riskFraction

	// qty × fillPrice × (1 + commissionPtc) = capitalToRisk
	denom := fillPrice * (1 + bm.Parameters.CommissionPtc)
	if denom <= 0 {
		return nil
	}
	quantity := capitalToRisk / denom

	order, err := models.NewMarketOrder(
		st.nextOrderID(), st.nextTradeID(),
		fillPrice, quantity,
		side, bm.Parameters.CommissionPtc,
		signal.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to open %s position at %v: %w", side, signal.Timestamp, err)
	}
	st.orders = append(st.orders, *order)

	commission := quantity * fillPrice * bm.Parameters.CommissionPtc
	if side.IsBuy() {
		// Long open: pay notional + commission.
		st.cash -= quantity*fillPrice + commission
	} else {
		// Short open: receive notional, pay commission. The notional is
		// held implicitly as collateral against the borrowed asset; we
		// don't track it separately because reverse-on-opposite always
		// closes before opening the next side.
		st.cash += quantity*fillPrice - commission
	}

	st.open = models.NewPosition(st.nextPositionID(), side, *order, signal.Timestamp)
	return nil
}

// closePosition closes the currently-open position at the signal price,
// applying adverse slippage, computing realized PnL, and crediting cash.
func (bm *BacktestModule) closePosition(st *state, signal models.Signal) error {
	if st.open == nil {
		return nil
	}

	pos := st.open
	qty := pos.EntryOrder.Quantity
	entryPrice := pos.EntryOrder.Price
	commissionPtc := bm.Parameters.CommissionPtc

	// Exit side is the opposite of entry.
	exitSide := pos.Side.Opposite()
	fillPrice := applyExitSlippage(signal.Price, pos.Side, bm.Parameters.Slippage)

	exitOrder, err := models.NewMarketOrder(
		st.nextOrderID(), st.nextTradeID(),
		fillPrice, qty,
		exitSide, commissionPtc,
		signal.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to close %s position at %v: %w", pos.Side, signal.Timestamp, err)
	}
	st.orders = append(st.orders, *exitOrder)

	entryCommission := qty * entryPrice * commissionPtc
	exitCommission := qty * fillPrice * commissionPtc

	var pnl float64
	if pos.IsLong() {
		// Long close: receive (qty × exit) − exitCommission.
		st.cash += qty*fillPrice - exitCommission
		pnl = (fillPrice-entryPrice)*qty - entryCommission - exitCommission
	} else {
		// Short close: pay (qty × exit) + exitCommission to buy back.
		st.cash -= qty*fillPrice + exitCommission
		pnl = (entryPrice-fillPrice)*qty - entryCommission - exitCommission
	}

	pnlPct := 0.0
	if grossNotional := qty * entryPrice; grossNotional > 0 {
		pnlPct = pnl / grossNotional * 100
	}

	closedAt := signal.Timestamp
	pos.ExitOrder = exitOrder
	pos.PnL = pnl
	pos.PnLPct = pnlPct
	pos.ClosedAt = &closedAt

	st.positions = append(st.positions, *pos)
	st.open = nil
	return nil
}

// applyEntrySlippage applies adverse slippage on entry: longs pay up, shorts
// receive less.
func applyEntrySlippage(price float64, side models.OrderSide, slippage float64) float64 {
	if side.IsBuy() {
		return price * (1 + slippage)
	}
	return price * (1 - slippage)
}

// applyExitSlippage applies adverse slippage on exit, where the side argument
// is the *position* side (not the exit-order side): closing a long sells low,
// closing a short buys high.
func applyExitSlippage(price float64, positionSide models.OrderSide, slippage float64) float64 {
	if positionSide.IsBuy() {
		return price * (1 - slippage)
	}
	return price * (1 + slippage)
}
