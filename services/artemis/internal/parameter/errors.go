package parameter

import "fmt"

var (
	ErrConvertFloatToInt = func(value float64) error {
		return fmt.Errorf("float value %v cannot be converted to int", value)
	}

	ErrConvertToInt = func(value any) error {
		return fmt.Errorf("cannot convert %T to int", value)
	}

	ErrConvertToFloat = func(value any) error {
		return fmt.Errorf("cannot convert %T to float", value)
	}

	ErrConvertToBool = func(value any) error {
		return fmt.Errorf("cannot convert %T to bool", value)
	}

	ErrNumericConstraint = func(value, min, max any) error {
		return fmt.Errorf("value %v is not between %v and %v", value, min, max)
	}

	ErrSelectConstraint = func(value any, options []string) error {
		return fmt.Errorf("value %v is not among the options: %v", value, options)
	}
)
