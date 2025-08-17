package parameter

import "fmt"

// ValidateValue validates a value against this parameter definition
func (pd *ParameterDefinition) ValidateValue(value any) error {
	switch pd.Type {
	case ParameterInt:
		val, err := pd.convertToInt(value)
		if err != nil {
			return err
		}
		return pd.validateNumericConstraints(float64(val))

	case ParameterFloat:
		val, err := pd.convertToFloat(value)
		if err != nil {
			return err
		}
		return pd.validateNumericConstraints(val)

	case ParameterBool:
		if _, err := pd.convertToBool(value); err != nil {
			return err
		}

	case ParameterSelect:
		str := fmt.Sprintf("%v", value)
		if err := pd.validateSelectConstraints(str); err != nil {
			return err
		}
	}
	return nil
}

// // IsValid checks that parameter type is valid
// func (pt ParameterType) isValid() bool {
// 	switch pt {
// 	case ParameterInt, ParameterFloat, ParameterBool, ParameterSelect:
// 		return true
// 	default:
// 		return false
// 	}
// }

// validateNumericConstraints checks that value is between min and max
func (pd *ParameterDefinition) validateNumericConstraints(value float64) error {
	if pd.Numeric.Min == nil || pd.Numeric.Max == nil {
		panic("min and max cannot be nil")
	}

	if value < *pd.Numeric.Min || value > *pd.Numeric.Max {
		return ErrNumericConstraint(value, *pd.Numeric.Min, pd.Numeric.Max)
	}
	return nil
}

// validateSelectConstraints checks that value is one of the options
func (pd *ParameterDefinition) validateSelectConstraints(value string) error {
	for _, option := range pd.Options {
		if option == value {
			return nil
		}
	}
	return ErrSelectConstraint(value, pd.Options)
}
