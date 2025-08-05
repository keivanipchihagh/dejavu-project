package indicators

type BaseIndicator struct {
	code        string
	title       string
	description string
	category    string
	tags        []string
	parameters  map[string]any
}

type Indicator interface {
	Code() string
	Title() string
	Description() string
	Category() string
	Tags() []string
	Parameters() map[string]any
	Calculate(values []float64) ([]float64, error)
}

func (i *BaseIndicator) GetCode() string {
	return i.code
}

func (i *BaseIndicator) GetTitle() string {
	return i.title
}

func (i *BaseIndicator) GetDescription() string {
	return i.description
}

func (i *BaseIndicator) GetCategory() string {
	return i.category
}

func (i *BaseIndicator) GetTags() []string {
	return i.tags
}

func (i *BaseIndicator) GetParameters() map[string]any {
	return i.parameters
}

func (i *BaseIndicator) Calculate(values []float64) ([]float64, error) {
	panic("not implemented")
}
