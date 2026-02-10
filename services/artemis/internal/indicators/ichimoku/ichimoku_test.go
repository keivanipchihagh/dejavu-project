package ichimoku

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestIchimoku(t *testing.T) {
	ichimoku := NewIchimoku()
	ichimoku.Run(utils.FieldType("close"), []hermesModels.CandleStick{
		{Close: 100},
	})
}

func TestIchimoku_CalculateMidpoint(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		period   int
		expected []float64
	}{
		{name: "test 1", values: []float64{100, 101, 102, 103, 104}, period: 3, expected: []float64{101, 102, 103}},
		{name: "test 2", values: []float64{100, 101, 102, 103, 104}, period: 4, expected: []float64{101.5, 102.5, 103.5}},
		{name: "test 3", values: []float64{100, 101, 102, 103, 104}, period: 5, expected: []float64{101.66666666666666, 102.66666666666666, 103.66666666666666}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := calculateMidpoint(test.values, test.period)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestIchimoku_CalculateSenkouSpanA(t *testing.T) {
	tests := []struct {
		name      string
		tenkanSen []float64
		kijunSen  []float64
		expected  []float64
	}{
		{name: "test 1", tenkanSen: []float64{100, 101, 102, 103, 104}, kijunSen: []float64{100, 101, 102, 103, 104}, expected: []float64{100.5, 101.5, 102.5, 103.5}},
		{name: "test 2", tenkanSen: []float64{100, 101, 102, 103, 104}, kijunSen: []float64{100, 101, 102, 103, 104}, expected: []float64{100.5, 101.5, 102.5, 103.5}},
		{name: "test 3", tenkanSen: []float64{100, 101, 102, 103, 104}, kijunSen: []float64{100, 101, 102, 103, 104}, expected: []float64{100.5, 101.5, 102.5, 103.5}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := calculateSenkouSpanA(test.tenkanSen, test.kijunSen)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestIchimoku_CalculateChikouSpan(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		period   int
		expected []float64
	}{
		{name: "test 1", values: []float64{100, 101, 102, 103, 104}, period: 3, expected: []float64{101, 102, 103}},
		{name: "test 2", values: []float64{100, 101, 102, 103, 104}, period: 4, expected: []float64{101.5, 102.5, 103.5}},
		{name: "test 3", values: []float64{100, 101, 102, 103, 104}, period: 5, expected: []float64{101.66666666666666, 102.66666666666666, 103.66666666666666}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := calculateChikouSpan(test.values, test.period)
			assert.Equal(t, test.expected, result)
		})
	}
}
