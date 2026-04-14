package utils

import "fmt"

// ParseFloat converts a string to a float64.
func ParseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

// ParseInt converts a string to an int64.
func ParseInt(s string) int64 {
	var i int64
	fmt.Sscanf(s, "%d", &i)
	return i
}
