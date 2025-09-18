package backtest

import (
    "testing"
    "time"

    "github.com/dejavu-project/services/artemis/pkg/models"
    "github.com/shopspring/decimal"
)

func TestRunner_RunBacktest_BasicBuySell(t *testing.T) {
    config := &models.BacktestConfig{
        InitialCapital: decimal.NewFromInt(10000),
        CommissionPtc:  decimal.NewFromFloat(0.001),
    }

    runner, err := NewBacktest(config)
    if err != nil {
        t.Fatalf("failed to create runner: %v", err)
    }

    t0 := time.Now().Add(-time.Hour)
    t1 := time.Now()

    priceBuy := decimal.NewFromInt(100)
    priceSell := decimal.NewFromInt(110)

    signals := []*models.Signal{
        {Side: models.SignalSideBuy, Price: priceBuy, CreatedAt: t0},
        {Side: models.SignalSideSell, Price: priceSell, CreatedAt: t1},
    }

    if err := runner.RunBacktest(signals); err != nil {
        t.Fatalf("RunBacktest failed: %v", err)
    }

    if len(runner.Orders) != 3 {
        t.Fatalf("expected 3 orders (open long, close long, open short), got %d", len(runner.Orders))
    }
    if len(runner.Trades) != 3 {
        t.Fatalf("expected 3 trades, got %d", len(runner.Trades))
    }
    if runner.Position == nil || !runner.Position.IsShort() || !runner.Position.IsOpen() {
        t.Fatalf("expected final open short position")
    }

    // Compute expected quantities and cash progression
    qLong := config.InitialCapital.Div(priceBuy.Mul(decimal.NewFromInt(1).Add(config.CommissionPtc)))
    cashAfterBuy := config.InitialCapital.Sub(qLong.Mul(priceBuy).Mul(decimal.NewFromInt(1).Add(config.CommissionPtc)))
    proceedsCloseLong := qLong.Mul(priceSell).Mul(decimal.NewFromInt(1).Sub(config.CommissionPtc))
    cashAfterCloseLong := cashAfterBuy.Add(proceedsCloseLong)
    qShort := cashAfterCloseLong.Div(priceSell)
    if !runner.Position.Quantity.Equal(qShort) {
        t.Fatalf("unexpected short quantity. expected %s, got %s", qShort.String(), runner.Position.Quantity.String())
    }
}


