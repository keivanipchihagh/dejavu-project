package parameter

import (
	"strconv"
)

// convertToInt converts value to int64
func (pd *ParameterDefinition) convertToInt(value any) (int64, error) {
	switch v := value.(type) {
	case int32:
		return int64(v), nil
	case int64:
		return v, nil
	case float64:
		if v == float64(int64(v)) {
			return int64(v), nil
		}
		return 0, ErrConvertFloatToInt(v)
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, ErrConvertToInt(value)
	}
}

// convertToFloat converts value to float
func (pd *ParameterDefinition) convertToFloat(value any) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float64:
		return v, nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, ErrConvertToFloat(value)
	}
}

// convertToBool converts value to bool
func (pd *ParameterDefinition) convertToBool(value any) (bool, error) {
	switch v := value.(type) {
	case bool:
		return v, nil
	case string:
		return strconv.ParseBool(v)
	default:
		return false, ErrConvertToBool(value)
	}
}
