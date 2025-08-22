package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/prometheus"
	"github.com/dejavu-project/pkg/reflection"
)

type Fields map[string]interface{}

var (
	ErrUnknownColumn = errors.New("unknown column")
)

type RepoImpl[T any] struct {
	ServiceName          string
	TableName            string
	TableSchema          string
	PrimaryKeys          []string
	NonPrimaryKeyColumns []string
	Columns              []string
	Client               *PostgresClient
}

type Repo[T any] interface {
	Create(ctx context.Context, entity T) (T, error)
	List(ctx context.Context, conditions Fields, bindList *[]T) error
	Get(ctx context.Context, conditions Fields, bindStruct *T) error
	Delete(ctx context.Context, conditions Fields) error
	InitTable(ctx context.Context) error
}

func (r *RepoImpl[T]) metricWrapper(fn func() error) (err error) {
	start := time.Now()
	funcName := reflection.GetCallerFuncName(2)

	defer func() {
		success := "true"
		if err != nil {
			success = "false"
		}

		prometheus.GetMetrics().
			FunctionDuration.
			WithLabelValues(r.ServiceName, funcName, r.TableName, success).
			Observe(time.Since(start).Seconds())
	}()

	// call the actual function, capture its error in the named return
	err = fn()
	return
}

func (r *RepoImpl[T]) Create(ctx context.Context, entity T) (*T, error) {
	var result T

	err := r.metricWrapper(func() error {
		var query strings.Builder
		var placeholders []string
		var values []interface{}

		for i, col := range r.Columns {
			placeholders = append(placeholders, "$"+strconv.Itoa(i+1))
			val := reflection.GetFieldValue(entity, col)
			values = append(values, val)
		}

		query.WriteString("INSERT INTO ")
		query.WriteString(r.TableName)
		query.WriteString(" (")
		query.WriteString(strings.Join(r.Columns, ","))
		query.WriteString(") VALUES (")
		query.WriteString(strings.Join(placeholders, ","))
		query.WriteString(") RETURNING ")
		query.WriteString(strings.Join(r.Columns, ","))

		// Prepare scan args for all columns
		scanArgs := make([]interface{}, len(r.Columns))
		// Use reflection to get pointers to the fields of result
		for i, col := range r.Columns {
			scanArgs[i] = reflection.GetFieldAddr(&result, col)
		}

		return r.Client.QueryRow(ctx, query.String(), values...).Scan(scanArgs...)
	})

	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *RepoImpl[T]) List(ctx context.Context, conditions Fields, bindList *[]T) error {
	return r.metricWrapper(func() error {
		var query strings.Builder
		var values []interface{}

		query.WriteString("SELECT ")
		query.WriteString(strings.Join(r.Columns, ","))
		query.WriteString(" FROM ")
		query.WriteString(r.TableName)

		// Add WHERE clause if conditions are provided
		if len(conditions) > 0 {
			columns, conditionValues, err := r.separateColumnsAndValues(conditions)
			if err != nil {
				return err
			}

			var whereConditions []string
			for i, col := range columns {
				whereConditions = append(whereConditions, col+"=$"+strconv.Itoa(i+1))
			}
			values = append(values, conditionValues...)

			query.WriteString(" WHERE ")
			query.WriteString(strings.Join(whereConditions, " AND "))
		}

		rows, err := r.Client.Query(ctx, query.String(), values...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var entity T
			// Prepare scan args for all columns
			scanArgs := make([]interface{}, len(r.Columns))
			// Use reflection to get pointers to the fields of entity
			for i, col := range r.Columns {
				scanArgs[i] = reflection.GetFieldAddr(&entity, col)
			}

			if err := rows.Scan(scanArgs...); err != nil {
				return err
			}
			*bindList = append(*bindList, entity)
		}

		return rows.Err()
	})
}

func (r *RepoImpl[T]) Delete(ctx context.Context, conditions Fields) error {
	return r.metricWrapper(func() error {
		var query strings.Builder
		columns, values, err := r.separateColumnsAndValues(conditions)
		if err != nil {
			return err
		}

		query.WriteString("DELETE FROM ")
		query.WriteString(r.TableName)
		query.WriteString(" WHERE ")
		query.WriteString(strings.Join(columns, " AND "))

		_, err = r.Client.Exec(ctx, query.String(), values...)
		return err
	})
}

func (r *RepoImpl[T]) Get(ctx context.Context, conditions Fields, bindStruct *T) error {
	return r.metricWrapper(func() error {
		var query strings.Builder
		var values []interface{}

		query.WriteString("SELECT ")
		query.WriteString(strings.Join(r.Columns, ","))
		query.WriteString(" FROM ")
		query.WriteString(r.TableName)

		// Add WHERE clause if conditions are provided
		if len(conditions) > 0 {
			columns, conditionValues, err := r.separateColumnsAndValues(conditions)
			if err != nil {
				return err
			}

			var whereConditions []string
			for i, col := range columns {
				whereConditions = append(whereConditions, col+"=$"+strconv.Itoa(i+1))
			}
			values = append(values, conditionValues...)

			query.WriteString(" WHERE ")
			query.WriteString(strings.Join(whereConditions, " AND "))
		}

		query.WriteString(" LIMIT 1")

		// Prepare scan args for all columns
		scanArgs := make([]interface{}, len(r.Columns))
		// Use reflection to get pointers to the fields of bindStruct
		for i, col := range r.Columns {
			scanArgs[i] = reflection.GetFieldAddr(bindStruct, col)
		}

		return r.Client.QueryRow(ctx, query.String(), values...).Scan(scanArgs...)
	})
}

func (r *RepoImpl[T]) InitTable(ctx context.Context) error {
	return r.metricWrapper(func() error {
		_, err := r.Client.Exec(ctx, r.TableSchema)
		return err
	})
}
