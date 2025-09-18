package indicators

import "github.com/shopspring/decimal"

type indicator struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Acronym     string   `json:"acronym,omitempty"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags,omitempty"`
}

type Indicator interface {
	Calculate(values []decimal.Decimal) ([]decimal.Decimal, error)
}

// calculateChanges returns the changes between consecutive values
func (i *indicator) calculateChanges(values []decimal.Decimal) []decimal.Decimal {
	if len(values) < 2 {
		return []decimal.Decimal{}
	}
	changes := make([]decimal.Decimal, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j].Sub(values[j-1])
	}
	return changes
}

// calculateLosses returns the absolute values of negative changes
func (i *indicator) calculateLosses(values []decimal.Decimal) []decimal.Decimal {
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
func (i *indicator) calculateGains(values []decimal.Decimal) []decimal.Decimal {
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

// average returns the average value of a slice
func (i *indicator) average(values []decimal.Decimal) decimal.Decimal {
	var sum decimal.Decimal
	for _, v := range values {
		sum = sum.Add(v)
	}
	return sum.Div(decimal.NewFromInt(int64(len(values))))
}
