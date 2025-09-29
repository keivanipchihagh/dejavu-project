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
