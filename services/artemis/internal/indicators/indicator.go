package indicators

type indicator struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Acronym     string   `json:"acronym,omitempty"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags,omitempty"`
}

type Indicator interface {
	Calculate(values []float64) ([]float64, error)
}

func (i *indicator) Calculate(values []float64) ([]float64, error) {
	panic("not implemented")
}
