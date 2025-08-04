package indicators

type Indicator struct {
	code        string
	title       string
	description string
	category    string
	tags        []string
	parameters  map[string]any
}

func (i *Indicator) GetCode() string {
	return i.code
}

func (i *Indicator) GetTitle() string {
	return i.title
}

func (i *Indicator) GetDescription() string {
	return i.description
}

func (i *Indicator) GetCategory() string {
	return i.category
}

func (i *Indicator) GetTags() []string {
	return i.tags
}

func (i *Indicator) GetParameters() map[string]any {
	return i.parameters
}

func (i *Indicator) Calculate(values []float64) ([]float64, error) {
	panic("not implemented")
}
