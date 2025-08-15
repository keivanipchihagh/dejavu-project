package strategies

type strategy struct {
	code        string
	title       string
	description string
	category    string
	tags        []string
}

type Strategy interface {
	Code() string
	Title() string
	Description() string
	Category() string
	Tags() []string
	Run(values []float64) ([]float64, error)
}

func (s *strategy) Code() string        { return s.code }
func (s *strategy) Title() string       { return s.title }
func (s *strategy) Description() string { return s.description }
func (s *strategy) Category() string    { return s.category }
func (s *strategy) Tags() []string      { return s.tags }

func (i *strategy) Run(values []float64) ([]float64, error) {
	panic("not implemented")
}
