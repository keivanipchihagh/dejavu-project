package utils

import (
	"reflect"
	"strings"
)

func StructToMapSlices(v any) map[string][]float64 {
	out := make(map[string][]float64)

	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}

	rt := rv.Type()
	if rv.Kind() != reflect.Struct {
		return out
	}

	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)

		// Get json tag name if present
		key := field.Tag.Get("json")
		if key == "" {
			key = field.Name
		} else {
			key = strings.Split(key, ",")[0]
		}

		// Skip "-" fields
		if key == "-" || key == "" {
			continue
		}

		val := rv.Field(i)

		// Only accept fields of type []*float64
		if val.Kind() == reflect.Slice {
			elemType := val.Type().Elem()
			if elemType.Kind() == reflect.Pointer && elemType.Elem().Kind() == reflect.Float64 {
				out[key] = val.Interface().([]float64)
			}
		}
	}

	return out
}
