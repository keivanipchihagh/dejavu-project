package utils

import "github.com/shopspring/decimal"

// Sum returns the sum of a slice of decimal.Decimal
func Sum(values []decimal.Decimal) decimal.Decimal {
	sum := decimal.Zero
	for _, value := range values {
		sum = sum.Add(value)
	}
	return sum
}

// Average returns the average of a slice of decimal.Decimal
func Average(values []decimal.Decimal) decimal.Decimal {
	return Sum(values).Div(decimal.NewFromInt(int64(len(values))))
}

// calculateLosses returns the absolute values of negative changes
func CalculateLosses(values []decimal.Decimal) []decimal.Decimal {
	if len(values) < 2 {
		return []decimal.Decimal{}
	}
	changes := make([]decimal.Decimal, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j].Sub(values[j-1])
		if changes[j-1].GreaterThan(decimal.Zero) {
			changes[j-1] = decimal.Zero
		} else if changes[j-1].LessThan(decimal.Zero) {
			// Convert negative changes to positive values for loss calculation
			changes[j-1] = changes[j-1].Abs()
		}
	}
	return changes
}

// calculateGains returns the absolute values of positive changes
func CalculateGains(values []decimal.Decimal) []decimal.Decimal {
	if len(values) < 2 {
		return []decimal.Decimal{}
	}
	changes := make([]decimal.Decimal, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j].Sub(values[j-1])
		if changes[j-1].LessThan(decimal.Zero) {
			changes[j-1] = decimal.Zero
		} else if changes[j-1].GreaterThan(decimal.Zero) {
			// Convert positive changes to positive values for gain calculation
			changes[j-1] = changes[j-1].Abs()
		}
	}
	return changes
}
