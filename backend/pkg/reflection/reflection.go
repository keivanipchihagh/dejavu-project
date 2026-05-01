package reflection

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/iancoleman/strcase"
)

// GetFieldValue uses reflection to get the value of a field from a struct by name
func GetFieldValue(entity any, fieldName string) any {
	v := reflect.ValueOf(entity)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	name := strcase.ToCamel(unquoteColumn(fieldName))
	f := v.FieldByName(name)
	if !f.IsValid() {
		panic(fmt.Sprintf("no such field '%s' in type %s", name, v.Type().Name()))
	}

	return f.Interface()
}

// GetFieldAddr uses reflection to get the address of a field from a struct by name
func GetFieldAddr(entity any, fieldName string) any {
	v := reflect.ValueOf(entity)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	field := v.FieldByName(strcase.ToCamel(unquoteColumn(fieldName)))
	if field.CanAddr() {
		return field.Addr().Interface()
	}
	return nil
}

// unquoteColumn strips wrapping double quotes from a column name. Postgres
// reserved words (e.g. "group", "user") have to be quoted in SQL, but the
// Go struct field still uses the bare identifier — this lets the reflection
// helpers find the right field for both quoted and unquoted column names.
func unquoteColumn(col string) string {
	if len(col) >= 2 && col[0] == '"' && col[len(col)-1] == '"' {
		return col[1 : len(col)-1]
	}
	return col
}

// GetCallerFuncName returns the name of the function that called the current function
func GetCallerFuncName(depth int) string {
	pc, _, _, _ := runtime.Caller(1 + depth)
	strs := strings.Split(runtime.FuncForPC(pc).Name(), ".")
	return strs[len(strs)-1]
}
