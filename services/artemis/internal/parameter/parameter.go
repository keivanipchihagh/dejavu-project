package parameter

import "fmt"

// ParameterType enumerates supported input types.
type ParameterType int

const (
	ParameterInt ParameterType = iota
	ParameterFloat
	ParameterBool
	ParameterSelect
)

// NumericConstraints holds constraints for numeric parameters
type NumericConstraints struct {
	Min  *float64 `json:"min"`
	Max  *float64 `json:"max"`
	Step *float64 `json:"step"`
}

// ParameterDefinition describes one configurable input.
type ParameterDefinition struct {
	Name        string        `json:"name" validate:"required"`
	Type        ParameterType `json:"type" validate:"required"`
	Title       string        `json:"title" validate:"required"`
	Description string        `json:"description" validate:"required"`
	Default     any           `json:"default" validate:"required"`
	// Type-specific constraints
	Numeric *NumericConstraints `json:"numeric,omitempty"`
	Options []string            `json:"options"`
}

// GetDefaultValue returns the default value with proper type conversion
func (pd *ParameterDefinition) GetDefaultValue() (any, error) {
	switch pd.Type {
	case ParameterInt:
		return pd.convertToInt(pd.Default)
	case ParameterFloat:
		return pd.convertToFloat(pd.Default)
	case ParameterBool:
		return pd.convertToBool(pd.Default)
	case ParameterSelect:
		return fmt.Sprintf("%v", pd.Default), nil
	}
	return pd.Default, nil
}
