package utils

import (
	"strconv"

	"github.com/shopspring/decimal"
)

// ParseFloat converts a string to a float64.
// It returns 0 if the conversion fails.
func ParseFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

// ParseDecimal converts a string to a decimal.Decimal.
// It returns decimal.Zero if the conversion fails.
func ParseDecimal(s string) decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero
	}
	return d
}

// ParseInt64 converts a string to an int64.
// It returns 0 if the conversion fails.
func ParseInt64(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return i
}
