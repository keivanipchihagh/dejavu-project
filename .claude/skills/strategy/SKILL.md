---
name: strategy-writing
description: Use when asked to write a new strategy and update an existing strategy.
---

# Strategy Writing Skill

## Directory & File Layout

All strategies live in `backend/services/artemis/internal/strategies/`.

| Purpose | File | Naming |
|---------|------|--------|
| Strategy logic | `{name}.go` | Lowercase, snake_case (e.g. `rsi.go`, `macd_crossover.go`) |
| Tests | `{name}_test.go` | Same base name |
| Registry | `strategies.go` | One-time registration of all strategies |

## Struct Anatomy

Every strategy has three types, a constructor, and a `Run` method:

```go
// 1. Wrapper — holds parameters, metadata, and indicator reference(s)
type MyStrategy struct {
    MyStrategyParameters
    models.Strategy
    indicator *indicators.SomeIndicator
}

// 2. Parameters — embeds indicator params + adds strategy-specific thresholds
type MyStrategyParameters struct {
    indicators.SomeIndicatorParameters                // Embedded → auto-flattened in UI
    Threshold float64 `json:"threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"70"`
}

// 3. Constructor — wires indicator + populates strategy metadata
func NewMyStrategy() *MyStrategy { ... }
```

### Key design rules

- **Strategies consume indicators** — never duplicate indicator math. Instantiate the indicator in the constructor and call its `Run` in yours.
- **Embed indicator parameters** — the `ExtractParameterSchema` flattens anonymous structs, so the UI shows all params (indicator + strategy) in one form.
- **Strategy-specific params** are thresholds, modes, or toggles that control signal generation — not indicator computation.

## The `Run` Method

```go
func (s *MyStrategy) Run(parameters MyStrategyParameters, candlesticks []models.CandleStick) ([]models.Signal, error) {
    // 1. Calculate indicator(s)
    // 2. Determine valid start index (after indicator warmup)
    // 3. Loop from start index, apply signal logic
    // 4. Create signals via models.NewSignal(price, side, timestamp)
    // 5. Return []models.Signal (empty slice if no signals, never nil)
}
```

### Signal creation

```go
price := utils.ExtractFieldValue(candlesticks[i], parameters.Field)
signal, err := models.NewSignal(price, models.OrderSideBuy, candlesticks[i].Timestamp)
```

- Always extract price from the candlestick at the signal bar using the parameter's `Field`.
- Signal timestamps must come from the candlestick, not generated.
- Return empty slice (not nil) when no signals are generated.

### Decomposition Rules

Break signal logic into small, testable helper functions. Common patterns:

| Signal Pattern | Helper Function | Signature |
|---------------|----------------|-----------|
| Line crossover (MACD-X, MA-X) | `detectCrossover(fast, slow []float64, i int) int` | Returns 1 (bullish), -1 (bearish), 0 (none) |
| Band penetration (BBands) | `checkBandCross(prevPrice, currPrice, upper, lower float64) int` | Returns 1 (buy), -1 (sell), 0 (none) |
| Threshold breach (RSI) | Inline (simple enough) | `if value > threshold` |

Guidelines:
- Helpers should be **pure functions** — no struct state, no side effects.
- If two strategies share logic (e.g., crossover detection), define it once and reuse.
- Wrap indicator errors with `fmt.Errorf("failed to calculate X: %w", err)` for context.

## Registration

In `strategies.go` → `InitRegistry()`:

```go
myStrat := NewMyStrategy()
RegisterStrategy(myStrat.Strategy, myStrat.Run)
```

## Writing Descriptions

Same Markdown conventions as indicators (rendered via `react-markdown`).

Structure:
1. **Opening bold line** — strategy name + one-line purpose
2. **`**Signal logic:**` section** — bullet each signal type:
   - **Buy** when [condition] — [interpretation]
   - **Sell** when [condition] — [interpretation]
3. **Classification paragraph** — state if it's trend-following, mean-reversion, momentum, etc. Note market conditions where it works best and where it struggles.
4. **`**References**` section** — 1-2 links

## Metadata Fields

| Field | Convention |
|-------|------------|
| `Name` | Full descriptive name: `"MACD Crossover"`, `"Bollinger Bands Breakout"` |
| `Acronym` | Short form: `"MACD-X"`, `"BB-BO"`, `"MA-X"` |
| `Category` | Match the primary indicator's category: `"Trend"`, `"Momentum"`, `"Volatility"` |
| `Tags` | Lowercase, hyphenated. Include signal type: `"crossover"`, `"mean-reversion"`, `"breakout"` |
| `Parameters` | Always `models.ExtractParameterSchema[MyStrategyParameters]()` |

## Error Handling

- Propagate indicator errors with `fmt.Errorf("failed to calculate X: %w", err)`.
- Validate parameter relationships (e.g., `fast_period < slow_period`) at the top of `Run` — return a descriptive `fmt.Errorf`.
- Signal creation errors (from `models.NewSignal`) should also be wrapped and returned.

## Writing Tests

File: `{name}_test.go`, package `strategies`.

### Shared test helper

The `ts(s int64) time.Time` function is defined once in `rsi_test.go` and available to all test files in the package. Use it for candlestick timestamps.

### Test structure

1. **Helper function unit tests** — test each signal detection helper in isolation.
2. **Signal generation tests** — table-driven, each case specifying:
   - `candlesticks` with explicit `Timestamp` values
   - All strategy parameters
   - `expectedBuySignals` and `expectedSellSignals` counts
   - `description` string for failure messages
3. **Error cases** — separate test function: insufficient data, empty candles, invalid parameter combos.

### Designing test datasets

**This is the hardest part.** Strategy tests fail when the dataset doesn't actually trigger the expected behavior. Rules:

1. **Compute indicator values mentally first** — understand where the indicator warmup ends and what the indicator values look like for your data.
2. **Crossover strategies**: Use data with a clear regime change (down → up or up → down) that produces a single clean crossover. Constant/linear data may NOT produce crossovers (e.g., a linear uptrend makes both fast and slow MAs rise in parallel — the fast is always above the slow, so no crossing happens).
3. **Threshold strategies**: Use extreme data (all-up for sell signals, all-down for buy signals) to guarantee threshold breaches.
4. **Band strategies**: Remember the band calculation includes the current bar. A spike at bar N widens the band at bar N, so the spike may not actually be outside the widened band. Use longer steady regions before the spike, or more extreme moves, or narrower `stdDevMul`.
5. **Flat/constant data** is the safest "no signals" test — avoids accidental crossovers from oscillation.
6. **Avoid oscillating data** (100, 100.5, 100, 100.5) for "no signals" tests — small oscillations can cause rapid crossovers in fast vs. slow MAs.

### What to verify

```go
// Count buy and sell signals
buySignals, sellSignals := 0, 0
for _, signal := range signals {
    if signal.Side == models.OrderSideBuy { buySignals++ }
    else { sellSignals++ }
}
assert.Equal(t, test.expectedBuySignals, buySignals)
assert.Equal(t, test.expectedSellSignals, sellSignals)

// All signal timestamps must be from valid candles (after warmup)
for _, signal := range signals {
    found := false
    for i := warmupIndex; i < len(candles); i++ {
        if signal.Timestamp == candles[i].Timestamp { found = true; break }
    }
    assert.True(t, found, "Signal timestamp should be after warmup")
}
```

### Test categories to cover

| Category | What to test |
|----------|-------------|
| Clear signal | Data with an obvious regime change → exact signal count |
| No signal | Flat/constant prices → 0 signals |
| Parameter variations | Different periods/thresholds on same data |
| Field variations | Test with `"close"` and `"high"` fields |
| Error cases | Insufficient data, empty data, invalid params |
| Both directions | At least one test producing buy signals, one producing sell signals |
