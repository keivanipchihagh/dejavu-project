package postgres

import "slices"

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
