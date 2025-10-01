package postgres

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/dejavu-project/pkg/reflection"
)

// separateColumnsAndValues splits the conditions into columns and values
func (r *RepositoryImpl[T]) separateColumnsAndValues(conditions Fields) ([]string, []interface{}, error) {
	var columns []string
	var values []interface{}
	for key, value := range conditions {
		if !slices.Contains(r.Columns, key) {
			return nil, nil, errors.New("sql: column not found")
		}
		columns = append(columns, key)
		values = append(values, value)
	}
	return columns, values, nil
}

// getWhereCondition returns the WHERE condition for the query
func (r *RepositoryImpl[T]) getWhereCondition(startIndex int, columns []string) string {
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

// getUpdateOnConflictClause returns the update clause for the ON CONFLICT clause
func (r *RepositoryImpl[T]) getUpdateOnConflictClause() string {
	nonPrimaryKeys := r.getNonPrimaryKeys()

	if len(nonPrimaryKeys) == 1 {
		column := nonPrimaryKeys[0]
		return column + " = excluded." + column
	}

	var query strings.Builder
	query.WriteString("(" + strings.Join(nonPrimaryKeys, ",") + ") = (")
	for i, column := range nonPrimaryKeys {
		query.WriteString("excluded." + column)
		if i != len(nonPrimaryKeys)-1 {
			query.WriteString(",")
		}
	}
	query.WriteString(")")
	return query.String()
}

// getNonPrimaryKeys returns the non-primary keys of the table
func (r *RepositoryImpl[T]) getNonPrimaryKeys() []string {
	nonPrimaryKeys := make([]string, 0, len(r.Columns))

	primarySet := make(map[string]struct{}, len(r.PrimaryKeys))
	for _, pk := range r.PrimaryKeys {
		primarySet[pk] = struct{}{}
	}

	for _, column := range r.Columns {
		if _, found := primarySet[column]; !found {
			nonPrimaryKeys = append(nonPrimaryKeys, column)
		}
	}

	return nonPrimaryKeys
}

// insertQuery returns the INSERT query and its values, and appends RETURNING id
func (r *RepositoryImpl[T]) insertQuery(entity T) ([]interface{}, strings.Builder) {
	var query strings.Builder
	var placeholders []string
	var values []interface{}

	for i, col := range r.Columns {
		placeholders = append(placeholders, "$"+strconv.Itoa(i+1))
		val := reflection.GetFieldValue(entity, col)
		values = append(values, val)
	}

	query.WriteString("INSERT INTO " + r.TableName)
	query.WriteString(" (" + strings.Join(r.Columns, ",") + ")")
	query.WriteString(" VALUES (" + strings.Join(placeholders, ",") + ")")

	return values, query
}
