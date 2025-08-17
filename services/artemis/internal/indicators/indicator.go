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

func (i *indicator) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	panic("not implemented")
}
