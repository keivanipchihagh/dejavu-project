package indicators

import (
	"testing"
)

// Test data: 50 price points representing a realistic market scenario
var testData = []float64{
	100.0, 101.5, 99.8, 102.1, 104.3, 103.7, 105.2, 107.1, 106.4, 108.9,
	110.2, 109.1, 111.5, 113.2, 112.8, 114.6, 116.3, 115.7, 117.9, 119.4,
	118.2, 120.7, 122.1, 121.5, 123.8, 125.3, 124.9, 126.4, 128.1, 127.6,
	129.3, 131.0, 130.4, 132.7, 134.2, 133.8, 135.5, 137.1, 136.7, 138.4,
	140.0, 139.6, 141.3, 142.8, 142.4, 144.1, 145.6, 145.2, 146.9, 148.5,
}

func TestSMA_Calculation(t *testing.T) {
	sma, _ := NewSMA(SMAParams{Period: 10})

	result, _ := sma.Calculate(testData)

	if len(result) == 0 {
		t.Error("SMA returned empty result")
	}

	// Verify result length
	expectedLength := len(testData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("SMA result length = %d, expected %d", len(result), expectedLength)
	}

	// Manual calculation for first SMA value (average of first 10 values)
	sum := 0.0
	for i := 0; i < 10; i++ {
		sum += testData[i]
	}
	expectedFirst := sum / 10.0

	if result[0] != expectedFirst {
		t.Errorf("SMA first value = %.6f, expected %.6f", result[0], expectedFirst)
	}

	t.Logf("SMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestEMA_Calculation(t *testing.T) {
	ema, _ := NewEMA(EMAParams{Period: 10})

	result, _ := ema.Calculate(testData)

	if len(result) == 0 {
		t.Error("EMA returned empty result")
	}

	// Verify result length
	expectedLength := len(testData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("EMA result length = %d, expected %d", len(result), expectedLength)
	}

	// First EMA should start as SMA of first 10 values
	sum := 0.0
	for i := 0; i < 10; i++ {
		sum += testData[i]
	}
	expectedFirst := sum / 10.0

	if result[0] != expectedFirst {
		t.Errorf("EMA first value = %.6f, expected %.6f", result[0], expectedFirst)
	}

	t.Logf("EMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestWMA_Calculation(t *testing.T) {
	wma, _ := NewWMA(WMAParams{Period: 10})

	result, _ := wma.Calculate(testData)

	if len(result) == 0 {
		t.Error("WMA returned empty result")
	}

	// Verify result length
	expectedLength := len(testData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("WMA result length = %d, expected %d", len(result), expectedLength)
	}

	// Manual calculation for first WMA value
	sum := 0.0
	weightSum := 0.0
	for i := 0; i < 10; i++ {
		weight := float64(i + 1)
		sum += weight * testData[i]
		weightSum += weight
	}
	expectedFirst := sum / weightSum

	if result[0] != expectedFirst {
		t.Errorf("WMA first value = %.6f, expected %.6f", result[0], expectedFirst)
	}

	t.Logf("WMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestHMA_Calculation(t *testing.T) {
	hma, _ := NewHMA(HMAParams{Period: 10})

	result, _ := hma.Calculate(testData)

	if len(result) == 0 {
		t.Error("HMA returned empty result")
	}

	// HMA has a more complex output length due to multiple WMA calculations
	if len(result) == 0 {
		t.Error("HMA should return at least one value")
	}

	t.Logf("HMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestDEMA_Calculation(t *testing.T) {
	dema, _ := NewDEMA(DEMAParams{Period: 10})

	result, _ := dema.Calculate(testData)

	if len(result) == 0 {
		t.Error("DEMA returned empty result")
	}

	// DEMA applies EMA twice, so the output length is reduced
	// First EMA: len(testData) - period + 1 = 41
	// Second EMA: 41 - period + 1 = 32
	expectedLength := len(testData) - 10 - 10 + 2 // 50 - 10 - 10 + 2 = 32
	if len(result) != expectedLength {
		t.Errorf("DEMA result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("DEMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestTEMA_Calculation(t *testing.T) {
	tema, _ := NewTEMA(TEMAParams{Period: 10})

	result, _ := tema.Calculate(testData)

	if len(result) == 0 {
		t.Error("TEMA returned empty result")
	}

	// TEMA applies EMA three times, so the output length is further reduced
	// First EMA: len(testData) - period + 1 = 41
	// Second EMA: 41 - period + 1 = 32
	// Third EMA: 32 - period + 1 = 23
	expectedLength := len(testData) - 10 - 10 - 10 + 3 // 50 - 10 - 10 - 10 + 3 = 23
	if len(result) != expectedLength {
		t.Errorf("TEMA result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("TEMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestKAMA_Calculation(t *testing.T) {
	kama, _ := NewKAMA(KAMAParams{Period: 10, FastPeriod: 2, SlowPeriod: 30})

	result, _ := kama.Calculate(testData)

	if len(result) == 0 {
		t.Error("KAMA returned empty result")
	}

	// Verify result length
	expectedLength := len(testData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("KAMA result length = %d, expected %d", len(result), expectedLength)
	}

	// First KAMA should be initialized with testData[period-1]
	expectedFirst := testData[9]
	if result[0] != expectedFirst {
		t.Errorf("KAMA first value = %.6f, expected %.6f", result[0], expectedFirst)
	}

	t.Logf("KAMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}

func TestTMA_Calculation(t *testing.T) {
	tma, _ := NewTMA(TMAParams{Period: 10})

	result, _ := tma.Calculate(testData)

	if len(result) == 0 {
		t.Error("TMA returned empty result")
	}

	// Verify result length
	expectedLength := len(testData) - 10 + 1 // 50 - 10 + 1 = 41
	if len(result) != expectedLength {
		t.Errorf("TMA result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("TMA: First=%.2f, Last=%.2f, Length=%d", result[0], result[len(result)-1], len(result))
}
