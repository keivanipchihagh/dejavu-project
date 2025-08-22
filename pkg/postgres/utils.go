package postgres

import (
	"slices"
	"strconv"
	"strings"
)

func (r *RepoImpl[T]) separateColumnsAndValues(conditions Fields) ([]string, []interface{}, error) {
	var columns []string
	var values []interface{}
	for key, value := range conditions {
		if !slices.Contains(r.Columns, key) {
			return nil, nil, ErrUnknownColumn
		}
		columns = append(columns, key)
		values = append(values, value)
	}
	return columns, values, nil
}

func (r *RepoImpl[T]) getWhereCondition(startIndex int, columns []string) string {
	idx := startIndex
	var query strings.Builder
	for i, fieldName := range columns {
		query.WriteString(fieldName + "=$" + strconv.Itoa(idx))
		if i != len(columns)-1 {
			query.WriteString(" AND ")
		}
		idx++
	}
	return query.String()
}
