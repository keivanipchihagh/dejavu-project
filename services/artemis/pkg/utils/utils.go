package utils

import (
	"reflect"

	"github.com/shopspring/decimal"
)

func StructToMap(input interface{}) map[string][]decimal.Decimal {
	result := make(map[string][]decimal.Decimal)

	v := reflect.ValueOf(input)
	t := reflect.TypeOf(input)

	// resolve pointer
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
		t = t.Elem()
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		tag := t.Field(i).Tag.Get("json")

		// fallback to field name
		if tag == "" {
			tag = t.Field(i).Name
		}

		if field.IsValid() && field.Type() == reflect.TypeOf([]decimal.Decimal{}) {
			result[tag] = field.Interface().([]decimal.Decimal)
		}
	}

	return result
}
