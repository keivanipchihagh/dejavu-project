package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

// Test data: 50 price points representing a realistic market scenario
var movingAverageTestData = []decimal.Decimal{
	decimal.NewFromFloat(100.0), decimal.NewFromFloat(101.5), decimal.NewFromFloat(99.8), decimal.NewFromFloat(102.1), decimal.NewFromFloat(104.3),
	decimal.NewFromFloat(103.7), decimal.NewFromFloat(105.2), decimal.NewFromFloat(107.1), decimal.NewFromFloat(106.4), decimal.NewFromFloat(108.9),
	decimal.NewFromFloat(110.2), decimal.NewFromFloat(109.1), decimal.NewFromFloat(111.5), decimal.NewFromFloat(113.2), decimal.NewFromFloat(112.8),
	decimal.NewFromFloat(114.6), decimal.NewFromFloat(116.3), decimal.NewFromFloat(115.7), decimal.NewFromFloat(117.9), decimal.NewFromFloat(119.4),
	decimal.NewFromFloat(118.2), decimal.NewFromFloat(120.7), decimal.NewFromFloat(122.1), decimal.NewFromFloat(121.5), decimal.NewFromFloat(123.8),
	decimal.NewFromFloat(125.3), decimal.NewFromFloat(124.9), decimal.NewFromFloat(126.4), decimal.NewFromFloat(128.1), decimal.NewFromFloat(127.6),
	decimal.NewFromFloat(129.3), decimal.NewFromFloat(131.0), decimal.NewFromFloat(130.4), decimal.NewFromFloat(132.7), decimal.NewFromFloat(134.2),
	decimal.NewFromFloat(133.8), decimal.NewFromFloat(135.5), decimal.NewFromFloat(137.1), decimal.NewFromFloat(136.7), decimal.NewFromFloat(138.4),
	decimal.NewFromFloat(140.0), decimal.NewFromFloat(139.6), decimal.NewFromFloat(141.3), decimal.NewFromFloat(142.8), decimal.NewFromFloat(142.4),
	decimal.NewFromFloat(144.1), decimal.NewFromFloat(145.6), decimal.NewFromFloat(145.2), decimal.NewFromFloat(146.9), decimal.NewFromFloat(148.5),
}

func TestSMA_Calculation(t *testing.T) {
	sma, _ := NewSMA(SMAParams{Period: 10})

	result, _ := sma.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("SMA returned empty result")
	}

	// Verify result length
	expectedLength := len(movingAverageTestData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("SMA result length = %d, expected %d", len(result), expectedLength)
	}

	// Manual calculation for first SMA value (average of first 10 values)
	sum := decimal.Zero
	for i := 0; i < 10; i++ {
		sum = sum.Add(movingAverageTestData[i])
	}
	expectedFirst := sum.Div(decimal.NewFromInt(10))

	if !result[0].Equal(expectedFirst) {
		t.Errorf("SMA first value = %s, expected %s", result[0].String(), expectedFirst.String())
	}

	t.Logf("SMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestEMA_Calculation(t *testing.T) {
	ema, _ := NewEMA(EMAParams{Period: 10})

	result, _ := ema.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("EMA returned empty result")
	}

	// Verify result length
	expectedLength := len(movingAverageTestData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("EMA result length = %d, expected %d", len(result), expectedLength)
	}

	// First EMA should start as SMA of first 10 values
	sum := decimal.Zero
	for i := 0; i < 10; i++ {
		sum = sum.Add(movingAverageTestData[i])
	}
	expectedFirst := sum.Div(decimal.NewFromInt(10))

	if !result[0].Equal(expectedFirst) {
		t.Errorf("EMA first value = %s, expected %s", result[0].String(), expectedFirst.String())
	}

	t.Logf("EMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestWMA_Calculation(t *testing.T) {
	wma, _ := NewWMA(WMAParams{Period: 10})

	result, _ := wma.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("WMA returned empty result")
	}

	// Verify result length
	expectedLength := len(movingAverageTestData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("WMA result length = %d, expected %d", len(result), expectedLength)
	}

	// Manual calculation for first WMA value
	sum := decimal.Zero
	weightSum := decimal.Zero
	for i := 0; i < 10; i++ {
		weight := decimal.NewFromInt(int64(i + 1))
		sum = sum.Add(weight.Mul(movingAverageTestData[i]))
		weightSum = weightSum.Add(weight)
	}
	expectedFirst := sum.Div(weightSum)

	if !result[0].Equal(expectedFirst) {
		t.Errorf("WMA first value = %s, expected %s", result[0].String(), expectedFirst.String())
	}

	t.Logf("WMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestHMA_Calculation(t *testing.T) {
	hma, _ := NewHMA(HMAParams{Period: 10})

	result, _ := hma.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("HMA returned empty result")
	}

	// HMA has a more complex output length due to multiple WMA calculations
	if len(result) == 0 {
		t.Error("HMA should return at least one value")
	}

	t.Logf("HMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestDEMA_Calculation(t *testing.T) {
	dema, _ := NewDEMA(DEMAParams{Period: 10})

	result, _ := dema.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("DEMA returned empty result")
	}

	// DEMA applies EMA twice, so the output length is reduced
	// First EMA: len(movingAverageTestData) - period + 1 = 41
	// Second EMA: 41 - period + 1 = 32
	expectedLength := len(movingAverageTestData) - 10 - 10 + 2 // 50 - 10 - 10 + 2 = 32
	if len(result) != expectedLength {
		t.Errorf("DEMA result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("DEMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestTEMA_Calculation(t *testing.T) {
	tema, _ := NewTEMA(TEMAParams{Period: 10})

	result, _ := tema.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("TEMA returned empty result")
	}

	// TEMA applies EMA three times, so the output length is further reduced
	// First EMA: len(movingAverageTestData) - period + 1 = 41
	// Second EMA: 41 - period + 1 = 32
	// Third EMA: 32 - period + 1 = 23
	expectedLength := len(movingAverageTestData) - 10 - 10 - 10 + 3 // 50 - 10 - 10 - 10 + 3 = 23
	if len(result) != expectedLength {
		t.Errorf("TEMA result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("TEMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestKAMA_Calculation(t *testing.T) {
	kama, _ := NewKAMA(KAMAParams{Period: 10})

	result, _ := kama.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("KAMA returned empty result")
	}

	// Verify result length
	expectedLength := len(movingAverageTestData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("KAMA result length = %d, expected %d", len(result), expectedLength)
	}

	// First KAMA should be initialized with SMA of first 10 values
	sum := decimal.Zero
	for i := 0; i < 10; i++ {
		sum = sum.Add(movingAverageTestData[i])
	}
	expectedFirst := sum.Div(decimal.NewFromInt(10))
	if !result[0].Equal(expectedFirst) {
		t.Errorf("KAMA first value = %s, expected %s", result[0].String(), expectedFirst.String())
	}

	t.Logf("KAMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestTMA_Calculation(t *testing.T) {
	tma, _ := NewTMA(TMAParams{Period: 10})

	result, _ := tma.Calculate(movingAverageTestData)

	if len(result) == 0 {
		t.Error("TMA returned empty result")
	}

	// Verify result length
	expectedLength := len(movingAverageTestData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("TMA result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("TMA: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}
