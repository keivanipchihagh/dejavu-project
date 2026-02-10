package rsi

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestRsi(t *testing.T) {
	rsi := NewRsi()
	rsi.Run(utils.FieldType("close"), []hermesModels.CandleStick{
		{Close: 100},
	})
}

func TestRsi_CalculateRSI(t *testing.T) {
	tests := []struct {
		name     string
		avgGain  float64
		avgLoss  float64
		rsiValue float64
	}{
		{name: "test 1", avgGain: 1.0, avgLoss: 0.5, rsiValue: 66.66666666666666},
		{name: "test 2", avgGain: 0.0, avgLoss: 1.0, rsiValue: 0.0},
		{name: "test 3", avgGain: 1.0, avgLoss: 0.0, rsiValue: 100.0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rsiValue := calculateRSI(test.avgGain, test.avgLoss)
			assert.Equal(t, test.rsiValue, rsiValue)
		})
	}
}
