package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

var maCandlesticks = []models.CandleStick{
	{Close: 10.0}, {Close: 11.0}, {Close: 12.0}, {Close: 13.0}, {Close: 14.0},
	{Close: 15.0}, {Close: 16.0}, {Close: 17.0}, {Close: 18.0}, {Close: 19.0},
}

// ---- SMA ----

func TestSma_Run(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		field       utils.FieldType
		expected    []float64
		expectedErr error
	}{
		{
			name:    "period 3 with 10 candles",
			candles: maCandlesticks,
			period:  3,
			field:   "close",
			expected: []float64{
				0, 0, 11.0, 12.0, 13.0, 14.0, 15.0, 16.0, 17.0, 18.0,
			},
		},
		{
			name:    "period 5 with 10 candles",
			candles: maCandlesticks,
			period:  5,
			field:   "close",
			expected: []float64{
				0, 0, 0, 0, 12.0, 13.0, 14.0, 15.0, 16.0, 17.0,
			},
		},
		{
			name:        "insufficient candles",
			candles:     maCandlesticks[:2],
			period:      5,
			field:       "close",
			expectedErr: pkg.ErrInsufficientCandles,
		},
		{
			name: "using high field",
			candles: []models.CandleStick{
				{High: 20.0}, {High: 22.0}, {High: 24.0}, {High: 26.0},
			},
			period:   3,
			field:    "high",
			expected: []float64{0, 0, 22.0, 24.0},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			sma := NewSma()
			output, err := sma.Run(SmaParameters{Period: test.period, Field: test.field}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			for i, expected := range test.expected {
				assert.InDelta(t, expected, output.Sma[i], 0.01, "SMA mismatch at index %d", i)
			}
		})
	}
}

// ---- EMA ----

func TestEma_Run(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		field       utils.FieldType
		expected    []float64
		expectedErr error
	}{
		{
			name:    "period 3 with 10 candles",
			candles: maCandlesticks,
			period:  3,
			field:   "close",
			// seed = avg(10,11,12) = 11, mult = 2/4 = 0.5
			// ema[2]=11, ema[3]=(13-11)*0.5+11=12, ema[4]=(14-12)*0.5+12=13, ...
			expected: []float64{0, 0, 11.0, 12.0, 13.0, 14.0, 15.0, 16.0, 17.0, 18.0},
		},
		{
			name:    "period 5 with 10 candles",
			candles: maCandlesticks,
			period:  5,
			field:   "close",
			// seed = avg(10..14) = 12, mult = 2/6 = 0.3333
			// ema[4]=12, ema[5]=(15-12)*0.3333+12=13, ema[6]=(16-13)*0.3333+13=14, ...
			expected: []float64{0, 0, 0, 0, 12.0, 13.0, 14.0, 15.0, 16.0, 17.0},
		},
		{
			name:        "insufficient candles",
			candles:     maCandlesticks[:2],
			period:      5,
			field:       "close",
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ema := NewEma()
			output, err := ema.Run(EmaParameters{Period: test.period, Field: test.field}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			for i, expected := range test.expected {
				assert.InDelta(t, expected, output.Ema[i], 0.01, "EMA mismatch at index %d", i)
			}
		})
	}
}

// ---- SMMA ----

func TestSmma_Run(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		field       utils.FieldType
		expected    []float64
		expectedErr error
	}{
		{
			name:    "period 3 with 10 candles",
			candles: maCandlesticks,
			period:  3,
			field:   "close",
			// seed = avg(10,11,12)=11, mult=1/3
			// smma[3] = (11*2 + 13)/3 = 35/3 ≈ 11.6667
			// smma[4] = (11.6667*2 + 14)/3 ≈ 12.4444
			expected: []float64{0, 0, 11.0, 11.6667, 12.4444, 13.2963, 14.1975, 15.1317, 16.0878, 17.0585},
		},
		{
			name:        "insufficient candles",
			candles:     maCandlesticks[:2],
			period:      5,
			field:       "close",
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			smma := NewSmma()
			output, err := smma.Run(SmmaParameters{Period: test.period, Field: test.field}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			for i, expected := range test.expected {
				assert.InDelta(t, expected, output.Smma[i], 0.01, "SMMA mismatch at index %d", i)
			}
		})
	}
}

// ---- WMA ----

func TestWma_Run(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		field       utils.FieldType
		expected    []float64
		expectedErr error
	}{
		{
			name:    "period 3 with 10 candles",
			candles: maCandlesticks,
			period:  3,
			field:   "close",
			// denom = 3*4/2 = 6
			// wma[2] = (10*1 + 11*2 + 12*3)/6 = 68/6 ≈ 11.3333
			// wma[3] = (11*1 + 12*2 + 13*3)/6 = 74/6 ≈ 12.3333
			expected: []float64{0, 0, 11.3333, 12.3333, 13.3333, 14.3333, 15.3333, 16.3333, 17.3333, 18.3333},
		},
		{
			name:    "period 5 with 10 candles",
			candles: maCandlesticks,
			period:  5,
			field:   "close",
			// denom = 5*6/2 = 15
			// wma[4] = (10*1+11*2+12*3+13*4+14*5)/15 = (10+22+36+52+70)/15 = 190/15 ≈ 12.6667
			expected: []float64{0, 0, 0, 0, 12.6667, 13.6667, 14.6667, 15.6667, 16.6667, 17.6667},
		},
		{
			name:        "insufficient candles",
			candles:     maCandlesticks[:2],
			period:      5,
			field:       "close",
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			wma := NewWma()
			output, err := wma.Run(WmaParameters{Period: test.period, Field: test.field}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			for i, expected := range test.expected {
				assert.InDelta(t, expected, output.Wma[i], 0.01, "WMA mismatch at index %d", i)
			}
		})
	}
}
