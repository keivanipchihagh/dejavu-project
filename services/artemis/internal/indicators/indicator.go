package indicators

import (
	"fmt"
	"slices"
)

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
	Min         int           `json:"min"`
	Max         int           `json:"max"`
	Step        int           `json:"step"`
	Options     []string      `json:"options"`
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

// ValidateAndFillParameters checks userParams against defs, fills defaults, and errors on bad input.
func (i *BaseIndicator) ValidateAndFillParameters(paramDefs []ParameterDefinition, parameters map[string]any) (map[string]any, error) {
	filled := make(map[string]any, len(paramDefs))

	for _, paramDef := range paramDefs {
		raw, ok := parameters[paramDef.Name]
		if !ok {
			// no value → use default
			filled[paramDef.Name] = paramDef.Default
			continue
		}

		switch paramDef.Type {
		case ParamInt:
			// accept integer
			var vInt int
			switch v := raw.(type) {
			case int:
				vInt = v
			case float64:
				vInt = int(v)
			default:
				return nil, fmt.Errorf("parameter %q must be integer but got %T", paramDef.Name, raw)
			}

			min := int(paramDef.Min)
			max := int(paramDef.Max)
			if vInt < min {
				return nil, fmt.Errorf("parameter %q = %d < minimum %d", paramDef.Name, vInt, min)
			}
			if vInt > max {
				return nil, fmt.Errorf("parameter %q = %d > maximum %d", paramDef.Name, vInt, max)
			}
			filled[paramDef.Name] = vInt

		case ParamFloat:
			// accept float64
			var vFloat float64
			switch v := raw.(type) {
			case float64:
				vFloat = v
			case int:
				vFloat = float64(v)
			default:
				return nil, fmt.Errorf("parameter %q must be float but got %T", paramDef.Name, raw)
			}

			min := float64(paramDef.Min)
			max := float64(paramDef.Max)
			if vFloat < min {
				return nil, fmt.Errorf("parameter %q = %v < minimum %v", paramDef.Name, vFloat, min)
			}
			if vFloat > max {
				return nil, fmt.Errorf("parameter %q = %v > maximum %v", paramDef.Name, vFloat, max)
			}
			filled[paramDef.Name] = vFloat

		case ParamBool:
			// boolean
			vBool, ok := raw.(bool)
			if !ok {
				return nil, fmt.Errorf("parameter %q must be bool but got %T", paramDef.Name, raw)
			}
			filled[paramDef.Name] = vBool

		case ParamString:
			// string
			vStr, ok := raw.(string)
			if !ok {
				return nil, fmt.Errorf("parameter %q must be string but got %T", paramDef.Name, raw)
			}
			filled[paramDef.Name] = vStr

		case ParamSelect:
			// select
			vStr, ok := raw.(string)
			if !ok {
				return nil, fmt.Errorf("parameter %q must be one of %v but got %T", paramDef.Name, paramDef.Options, raw)
			}
			valid := slices.Contains(paramDef.Options, vStr)
			if !valid {
				return nil, fmt.Errorf("parameter %q = %q is not in options %v", paramDef.Name, vStr, paramDef.Options)
			}
			filled[paramDef.Name] = vStr

		default:
			return nil, fmt.Errorf("parameter %q has unknown type %q", paramDef.Name, paramDef.Type)
		}
	}
	return filled, nil
}
