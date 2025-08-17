package strategies

import "github.com/shopspring/decimal"

type strategy struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Acronym     string   `json:"acronym,omitempty"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags,omitempty"`
}

type Strategy interface {
	Calculate(values []decimal.Decimal) ([]decimal.Decimal, error)
}

func (s *strategy) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	panic("not implemented")
}
