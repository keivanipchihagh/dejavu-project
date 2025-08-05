package indicators

// ParameterType enumerates supported input types.
type ParameterType string

const (
	ParamInt    ParameterType = "int"
	ParamFloat  ParameterType = "float"
	ParamBool   ParameterType = "bool"
	ParamString ParameterType = "string"
	ParamSelect ParameterType = "select"
)

// ParameterDefinition describes one configurable input.
type ParameterDefinition struct {
	Name        string        `json:"name" validate:"required"`
	Type        ParameterType `json:"type" validate:"required"`
	Title       string        `json:"title" validate:"required"`
	Description string        `json:"description" validate:"required"`
	Default     any           `json:"default" validate:"required"`
	Min         int32         `json:"min"`
	Max         int32         `json:"max"`
	Step        int32         `json:"step"`
}

type BaseIndicator struct {
	code        string
	title       string
	description string
	category    string
	tags        []string
	paramDefs   []ParameterDefinition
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

func (i *BaseIndicator) Code() string                  { return i.code }
func (i *BaseIndicator) Title() string                 { return i.title }
func (i *BaseIndicator) Description() string           { return i.description }
func (i *BaseIndicator) Category() string              { return i.category }
func (i *BaseIndicator) Tags() []string                { return i.tags }
func (i *BaseIndicator) GetParameters() map[string]any { return i.parameters }

func (i *BaseIndicator) Calculate(values []float64) ([]float64, error) {
	panic("not implemented")
}
