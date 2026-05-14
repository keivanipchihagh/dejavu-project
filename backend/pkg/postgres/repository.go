package postgres

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/prometheus"
	"github.com/dejavu-project/pkg/reflection"
)

type Fields map[string]any

type RepositoryImpl[T any] struct {
	ServiceName string
	TableName   string
	TableSchema string
	PrimaryKeys []string
	Columns     []string
	Client      *PostgresClient
}

type Repo[T any] interface {
	Create(ctx context.Context, entity T) error
	CreateBatch(ctx context.Context, entities []T) error
	CreateOrUpdate(ctx context.Context, entity T) error
	List(ctx context.Context, conditions Fields, bindStructs *[]T) error
	Get(ctx context.Context, conditions Fields, bindStruct *T) error
	Delete(ctx context.Context, conditions Fields) error
	Exists(ctx context.Context, conditions Fields) (bool, error)
	InitTable(ctx context.Context) error
}

func (r *RepositoryImpl[T]) metricWrapper(fn func() error) (err error) {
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

// Create inserts a new entity
func (r *RepositoryImpl[T]) Create(ctx context.Context, entity T) error {
	return r.metricWrapper(func() error {
		values, query := r.insertQuery(entity)

		// No RETURNING clause, no need to scan result
		_, err := r.Client.Exec(ctx, query.String(), values...)
		return err
	})
}

// CreateBatch inserts multiple entities at once using transactions
func (r *RepositoryImpl[T]) CreateBatch(ctx context.Context, entities []T) error {
	return r.metricWrapper(func() error {
		tx, err := r.Client.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() {
			// Only rollback if the transaction hasn't been committed yet
			_ = tx.Rollback(ctx)
		}()

		for _, entity := range entities {
			values, query := r.insertQuery(entity)

			// No RETURNING clause, no need to scan result
			_, err := tx.Exec(ctx, query.String(), values...)
			if err != nil {
				// If an error occurs, rollback and return the error
				_ = tx.Rollback(ctx)
				return err
			}
		}

		// Commit the transaction
		if err := tx.Commit(ctx); err != nil {
			return err
		}

		return nil
	})
}

// CreateOrUpdate creates or updates an entity
func (r *RepositoryImpl[T]) CreateOrUpdate(ctx context.Context, entity T) error {
	return r.metricWrapper(func() error {
		var query strings.Builder
		var placeholders []string
		var values []any

		for i, col := range r.Columns {
			placeholders = append(placeholders, "$"+strconv.Itoa(i+1))
			val := reflection.GetFieldValue(entity, col)
			values = append(values, val)
		}

		query.WriteString("INSERT INTO " + r.TableName)
		query.WriteString("(" + strings.Join(r.Columns, ",") + ")")
		query.WriteString("VALUES (" + strings.Join(placeholders, ",") + ")")
		query.WriteString("ON CONFLICT (" + strings.Join(r.PrimaryKeys, ",") + ")")

		if len(r.Columns)-len(r.PrimaryKeys) == 0 {
			// No non-primary keys
			query.WriteString(" DO NOTHING")
		} else {
			query.WriteString(" DO UPDATE SET " + r.getUpdateOnConflictClause())
		}

		// No RETURNING clause, no need to scan result
		_, err := r.Client.Exec(ctx, query.String(), values...)
		return err
	})
}

// List returns a list of entities
func (r *RepositoryImpl[T]) List(ctx context.Context, conditions Fields, bindList *[]T) error {
	return r.metricWrapper(func() error {
		var query strings.Builder
		var values []any

		// Separate columns and values from conditions
		columns, values, err := r.separateColumnsAndValues(conditions)
		if err != nil {
			return err
		}

		// Build the query
		query.WriteString("SELECT " + strings.Join(r.Columns, ","))
		query.WriteString(" FROM " + r.TableName)
		if len(columns) > 0 {
			query.WriteString(" WHERE " + r.getWhereCondition(1, columns))
		}
		rows, err := r.Client.Query(ctx, query.String(), values...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var entity T
			// Prepare scan args for all columns
			scanArgs := make([]any, len(r.Columns))
			// Use reflection to get pointers to the fields of entity
			for i, col := range r.Columns {
				scanArgs[i] = reflection.GetFieldAddr(&entity, col)
			}

			if err := rows.Scan(scanArgs...); err != nil {
				return err
			}

			// Append the entity to the bind slice
			*bindList = append(*bindList, entity)
		}

		return rows.Err()
	})
}

// ListPaged is List with an ORDER BY + LIMIT + OFFSET. orderBy must be
// a column name controlled by the caller (never user input — it is
// interpolated directly into the SQL). desc reverses the order.
// limit <= 0 falls back to 100; offset < 0 clamps to 0.
//
// Why a separate method: callers that need a fixed cap (e.g. listing
// per-user backtests / optimizations where rows carry MBs of JSONB)
// should not have to rely on filter conditions to stay safe. List()
// stays unbounded for catalog tables and small per-user lookups
// (alerts) where the caller has its own cap.
func (r *RepositoryImpl[T]) ListPaged(ctx context.Context, conditions Fields, orderBy string, desc bool, limit, offset int, bindList *[]T) error {
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	direction := "ASC"
	if desc {
		direction = "DESC"
	}
	return r.metricWrapper(func() error {
		var query strings.Builder
		columns, values, err := r.separateColumnsAndValues(conditions)
		if err != nil {
			return err
		}
		query.WriteString("SELECT " + strings.Join(r.Columns, ","))
		query.WriteString(" FROM " + r.TableName)
		if len(columns) > 0 {
			query.WriteString(" WHERE " + r.getWhereCondition(1, columns))
		}
		fmt.Fprintf(&query, " ORDER BY %s %s LIMIT %d OFFSET %d", orderBy, direction, limit, offset)

		rows, err := r.Client.Query(ctx, query.String(), values...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var entity T
			scanArgs := make([]any, len(r.Columns))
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

// Delete deletes an entity
func (r *RepositoryImpl[T]) Delete(ctx context.Context, conditions Fields) error {
	return r.metricWrapper(func() error {
		var query strings.Builder

		// Separate columns and values from conditions
		columns, values, err := r.separateColumnsAndValues(conditions)
		if err != nil {
			return err
		}

		// Build the query
		query.WriteString("DELETE FROM " + r.TableName)
		if len(columns) > 0 {
			query.WriteString(" WHERE " + r.getWhereCondition(1, columns))
		}

		// Execute the query
		_, err = r.Client.Exec(ctx, query.String(), values...)
		return err
	})
}

// DeleteAll deletes all entities
func (r *RepositoryImpl[T]) DeleteAll(ctx context.Context) error {
	return r.metricWrapper(func() error {
		_, err := r.Client.Exec(ctx, "DELETE FROM "+r.TableName)
		return err
	})
}

// Exists checks if an entity exists
func (r *RepositoryImpl[T]) Exists(ctx context.Context, conditions Fields) (bool, error) {
	var exists bool
	err := r.metricWrapper(func() error {
		var query strings.Builder

		// Separate columns and values from conditions
		columns, values, err := r.separateColumnsAndValues(conditions)
		if err != nil {
			return err
		}

		// Build the query
		query.WriteString("SELECT COUNT(*)")
		query.WriteString(" FROM " + r.TableName)
		if len(columns) > 0 {
			query.WriteString(" WHERE " + r.getWhereCondition(1, columns))
		}

		var count int
		err = r.Client.QueryRow(ctx, query.String(), values...).Scan(&count)
		if err != nil {
			return err
		}
		exists = count > 0
		return nil
	})

	if err != nil {
		return false, err
	}
	return exists, nil
}

// Get returns a single entity
func (r *RepositoryImpl[T]) Get(ctx context.Context, conditions Fields, bindStruct *T) error {
	return r.metricWrapper(func() error {
		var query strings.Builder
		var values []any

		// Separate columns and values from conditions
		columns, values, err := r.separateColumnsAndValues(conditions)
		if err != nil {
			return err
		}

		// Build the query
		query.WriteString("SELECT " + strings.Join(r.Columns, ","))
		query.WriteString(" FROM " + r.TableName)
		query.WriteString(" WHERE " + r.getWhereCondition(1, columns))
		query.WriteString(" LIMIT 1")

		// Prepare scan args for all columns
		scanArgs := make([]any, len(r.Columns))
		// Use reflection to get pointers to the fields of entity
		for i, col := range r.Columns {
			scanArgs[i] = reflection.GetFieldAddr(bindStruct, col)
		}

		return r.Client.QueryRow(ctx, query.String(), values...).Scan(scanArgs...)
	})
}

// InitTable creates the table
func (r *RepositoryImpl[T]) InitTable(ctx context.Context) error {
	return r.metricWrapper(func() error {
		_, err := r.Client.Exec(ctx, r.TableSchema)
		return err
	})
}
