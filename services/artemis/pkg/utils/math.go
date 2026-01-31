package utils

import (
	"math"
)

// Sum returns the sum of a slice of numbers
func Sum(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum = sum + value
	}
	return sum
}

// Average returns the average of a slice of numbers
func Average(values []float64) float64 {
	return Sum(values) / float64(len(values))
}

// CalculateLosses returns the absolute values of negative changes
func CalculateLosses(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}
	changes := make([]float64, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j] - values[j-1]
		if changes[j-1] > 0.0 {
			changes[j-1] = 0.0
		} else if changes[j-1] < 0.0 {
			// Convert negative changes to positive values for loss calculation
			changes[j-1] = math.Abs(changes[j-1])
		}
	}
	return changes
}

// CalculateGains returns the absolute values of positive changes
func CalculateGains(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}
	changes := make([]float64, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j] - values[j-1]
		if changes[j-1] < 0.0 {
			changes[j-1] = 0.0
		} else if changes[j-1] > 0.0 {
			// Convert positive changes to positive values for gain calculation
			changes[j-1] = math.Abs(changes[j-1])
		}
	}
	return changes
}
