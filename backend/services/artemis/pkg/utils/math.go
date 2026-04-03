package utils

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
