package utils

import (
	"strconv"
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
