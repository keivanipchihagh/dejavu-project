package reflection

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/iancoleman/strcase"
)

// GetFieldValue uses reflection to get the value of a field from a struct by name
func GetFieldValue(entity interface{}, fieldName string) interface{} {
	v := reflect.ValueOf(entity)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	f := v.FieldByName(strcase.ToCamel(fieldName))
	if !f.IsValid() {
		panic(fmt.Sprintf("no such field '%s' in type %s", strcase.ToCamel(fieldName), v.Type().Name()))
	}

	return f.Interface()
}

// GetFieldAddr uses reflection to get the address of a field from a struct by name
func GetFieldAddr(entity interface{}, fieldName string) interface{} {
	v := reflect.ValueOf(entity)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	field := v.FieldByName(strcase.ToCamel(fieldName))
	if field.CanAddr() {
		return field.Addr().Interface()
	}
	return nil
}

// GetCallerFuncName returns the name of the function that called the current function
func GetCallerFuncName(depth int) string {
	pc, _, _, _ := runtime.Caller(1 + depth)
	strs := strings.Split(runtime.FuncForPC(pc).Name(), ".")
	return strs[len(strs)-1]
}
