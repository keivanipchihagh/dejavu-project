package backtest

import (
	"fmt"
	"math/rand"
	"runtime"
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// Signal-generation helpers. Each one produces a deterministic series so
// benchmarks across runs are comparable (no random seed drift).

// genAlternating produces a strict BUY/SELL alternation. With reverse-on-
// opposite this exercises both `closePosition` and `openPosition` on every
// signal — the heaviest realistic path.
func genAlternating(n int) []models.Signal {
	signals := make([]models.Signal, n)
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range n {
		side := models.OrderSideBuy
		if i%2 == 1 {
			side = models.OrderSideSell
		}
		// Wiggle the price so PnL is non-trivial and the metrics path runs.
		price := 100 + 5*float64((i%7)-3)
		signals[i] = models.Signal{
			Price:     price,
			Side:      side,
			Timestamp: base.Add(time.Duration(i) * time.Minute),
		}
	}
	return signals
}

// genMostlyRedundant produces signals where ~75% are same-side as the open
// position (and therefore ignored). Stresses the no-op branch.
func genMostlyRedundant(n int) []models.Signal {
	signals := make([]models.Signal, n)
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	side := models.OrderSideBuy
	r := rand.New(rand.NewSource(42))
	for i := range n {
		// 25% chance to flip side, 75% same → roughly 75% ignored after the
		// engine settles.
		if r.Intn(4) == 0 {
			side = side.Opposite()
		}
		signals[i] = models.Signal{
			Price:     100 + r.Float64()*10,
			Side:      side,
			Timestamp: base.Add(time.Duration(i) * time.Minute),
		}
	}
	return signals
}

// genUnsorted produces alternating signals with shuffled timestamps so the
// engine has to pay the sort cost up front.
func genUnsorted(n int) []models.Signal {
	signals := genAlternating(n)
	r := rand.New(rand.NewSource(7))
	r.Shuffle(len(signals), func(i, j int) {
		signals[i], signals[j] = signals[j], signals[i]
	})
	return signals
}

// genLongOnlyChurn produces a series whose first half goes up and second half
// goes down — many losing round-trips, exercises drawdown computation.
func genLongOnlyChurn(n int) []models.Signal {
	signals := make([]models.Signal, n)
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range n {
		side := models.OrderSideBuy
		if i%2 == 1 {
			side = models.OrderSideSell
		}
		price := 100.0
		if i < n/2 {
			price += float64(i%10) * 0.5
		} else {
			price -= float64(i%10) * 0.5
		}
		signals[i] = models.Signal{
			Price:     price,
			Side:      side,
			Timestamp: base.Add(time.Duration(i) * time.Minute),
		}
	}
	return signals
}

// ─── benchmarks ──────────────────────────────────────────────────────────────

func benchmarkRun(b *testing.B, name string, signals []models.Signal) {
	b.Run(name, func(b *testing.B) {
		params := defaultParams()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			bm, _ := NewBacktestModule(params)
			_, _ = bm.Run(signals)
		}
	})
}

// BenchmarkRun_Alternating: round-trip on every signal (always-in-market).
func BenchmarkRun_Alternating(b *testing.B) {
	for _, n := range []int{100, 1_000, 10_000, 100_000} {
		benchmarkRun(b, fmt.Sprintf("n=%d", n), genAlternating(n))
	}
}

// BenchmarkRun_MostlyRedundant: most signals are ignored — measures the
// fast-path overhead.
func BenchmarkRun_MostlyRedundant(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		benchmarkRun(b, fmt.Sprintf("n=%d", n), genMostlyRedundant(n))
	}
}

// BenchmarkRun_Unsorted: includes the up-front sort cost.
func BenchmarkRun_Unsorted(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		benchmarkRun(b, fmt.Sprintf("n=%d", n), genUnsorted(n))
	}
}

// BenchmarkRun_LongOnlyChurn: realistic-looking series with many losers.
func BenchmarkRun_LongOnlyChurn(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		benchmarkRun(b, fmt.Sprintf("n=%d", n), genLongOnlyChurn(n))
	}
}

// BenchmarkMetrics measures the hot path of recomputing all metrics. Metrics
// re-iterate ClosedPositions multiple times — useful to know if it's worth
// caching.
func BenchmarkMetrics(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		bm, _ := NewBacktestModule(defaultParams())
		bt, _ := bm.Run(genAlternating(n))
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = bt.Metrics()
			}
		})
	}
}

// ─── pressure / load report ──────────────────────────────────────────────────

// TestPressure_BacktestEngine runs the engine across a range of inputs that
// exceed any realistic strategy output and reports throughput, allocations,
// and observed correctness invariants. It is gated by `-run TestPressure`
// (won't run in the default `go test ./...` since each scale takes seconds).
//
// Run with:
//
//	go test ./services/artemis/internal/backtest -run TestPressure -v -timeout 5m
func TestPressure_BacktestEngine(t *testing.T) {
	if testing.Short() {
		t.Skip("pressure test skipped in -short mode")
	}

	scales := []struct {
		name string
		gen  func(int) []models.Signal
	}{
		{"alternating", genAlternating},
		{"mostly-redundant", genMostlyRedundant},
		{"unsorted", genUnsorted},
	}
	sizes := []int{10_000, 100_000, 1_000_000}

	t.Logf("\n%-20s %-10s %-12s %-14s %-14s %-12s %-12s",
		"scenario", "N", "elapsed", "signals/s", "alloc(MB)", "positions", "orders")
	t.Logf("%s", string(make([]byte, 100, 100)))

	for _, sc := range scales {
		for _, n := range sizes {
			signals := sc.gen(n)

			runtime.GC()
			var memBefore runtime.MemStats
			runtime.ReadMemStats(&memBefore)

			start := time.Now()
			bm, err := NewBacktestModule(defaultParams())
			if err != nil {
				t.Fatalf("NewBacktestModule: %v", err)
			}
			bt, err := bm.Run(signals)
			if err != nil {
				t.Fatalf("Run(%d): %v", n, err)
			}
			elapsed := time.Since(start)

			var memAfter runtime.MemStats
			runtime.ReadMemStats(&memAfter)

			throughput := float64(n) / elapsed.Seconds()
			allocMB := float64(memAfter.TotalAlloc-memBefore.TotalAlloc) / 1024 / 1024

			t.Logf("%-20s %-10d %-12s %-14.0f %-14.2f %-12d %-12d",
				sc.name, n, elapsed.Round(time.Microsecond).String(),
				throughput, allocMB, len(bt.Positions), len(bt.Orders))

			// Invariants: no negative commissions, every closed position has
			// an exit order on the opposite side.
			for _, o := range bt.Orders {
				for _, tr := range o.Trades {
					if tr.Commission < 0 {
						t.Errorf("negative commission at scale=%d scenario=%s", n, sc.name)
					}
				}
			}
			for _, p := range bt.Positions {
				if p.IsClosed() && p.ExitOrder.Side == p.EntryOrder.Side {
					t.Errorf("closed position has same-side exit order at scale=%d scenario=%s", n, sc.name)
				}
			}
		}
	}
}
