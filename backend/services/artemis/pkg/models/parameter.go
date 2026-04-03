package models

import (
	"reflect"
	"strconv"
	"strings"
)

type ParameterType string

const (
	ParameterTypeInt    ParameterType = "int"
	ParameterTypeFloat  ParameterType = "float"
	ParameterTypeBool   ParameterType = "bool"
	ParameterTypeSelect ParameterType = "select"
)

type NumericConstraints struct {
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	Step float64 `json:"step"`
}

type ParameterField struct {
	Name    string              `json:"name"`
	Type    ParameterType       `json:"type"`
	Default any                 `json:"default"`
	Numeric *NumericConstraints `json:"numeric,omitempty"`
	Options []string            `json:"options,omitempty"`
}

// ExtractParameterSchema uses reflection to extract parameter metadata from struct tags.
// It handles embedded structs by flattening their fields.
func ExtractParameterSchema[T any]() []ParameterField {
	var zero T
	return extractFields(reflect.TypeOf(zero))
}

func extractFields(t reflect.Type) []ParameterField {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	var fields []ParameterField
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)

		// Flatten embedded structs
		if f.Anonymous {
			fields = append(fields, extractFields(f.Type)...)
			continue
		}

		name := f.Tag.Get("json")
		if name == "" || name == "-" {
			continue
		}
		name = strings.Split(name, ",")[0]

		param := ParameterField{Name: name}

		// Detect type
		switch f.Type.Kind() {
		case reflect.Int, reflect.Int32, reflect.Int64:
			param.Type = ParameterTypeInt
			if v, err := strconv.Atoi(f.Tag.Get("default")); err == nil {
				param.Default = v
			}
		case reflect.Float32, reflect.Float64:
			param.Type = ParameterTypeFloat
			if v, err := strconv.ParseFloat(f.Tag.Get("default"), 64); err == nil {
				param.Default = v
			}
		case reflect.Bool:
			param.Type = ParameterTypeBool
			if v, err := strconv.ParseBool(f.Tag.Get("default")); err == nil {
				param.Default = v
			}
		case reflect.String:
			param.Type = ParameterTypeSelect
			param.Default = f.Tag.Get("default")
		}

		// Numeric constraints
		minTag, maxTag, stepTag := f.Tag.Get("min"), f.Tag.Get("max"), f.Tag.Get("step")
		if minTag != "" || maxTag != "" || stepTag != "" {
			nc := &NumericConstraints{}
			if v, err := strconv.ParseFloat(minTag, 64); err == nil {
				nc.Min = v
			}
			if v, err := strconv.ParseFloat(maxTag, 64); err == nil {
				nc.Max = v
			}
			if v, err := strconv.ParseFloat(stepTag, 64); err == nil {
				nc.Step = v
			}
			param.Numeric = nc
		}

		// Options
		if opts := f.Tag.Get("options"); opts != "" {
			param.Options = strings.Split(opts, ",")
		}

		fields = append(fields, param)
	}

	return fields
}
