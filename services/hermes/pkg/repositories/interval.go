package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

type Interval struct {
	client *postgres.PostgresClient
}

type IntervalRepo interface {
	InitSchema(ctx context.Context) error
	Create(ctx context.Context, interval models.Interval) error
	Delete(ctx context.Context, name string) error
	GetAll(ctx context.Context) ([]*models.Interval, error)
}

func NewIntervalRepo(client *postgres.PostgresClient) IntervalRepo {
	interval := &Interval{
		client: client,
	}
	if err := interval.InitSchema(context.Background()); err != nil {
		panic(err)
	}
	return interval
}

func (r *Interval) InitSchema(ctx context.Context) error {
	// Create table
	query := `
		CREATE TABLE IF NOT EXISTS intervals (
			name VARCHAR(256) PRIMARY KEY,
			duration BIGINT NOT NULL,
		);
	`
	_, err := r.client.Exec(ctx, query)
	return err
}

func (r *Interval) Create(ctx context.Context, interval models.Interval) error {
	query := `
		INSERT INTO intervals (name, duration)
		VALUES ($1, $2)
	`
	_, err := r.client.Exec(ctx, query, interval.Name, interval.Duration)
	return err
}

func (r *Interval) Delete(ctx context.Context, name string) error {
	query := `
		DELETE FROM intervals
		WHERE name = $1
	`
	_, err := r.client.Exec(ctx, query, name)
	return err
}

func (r *Interval) GetAll(ctx context.Context) ([]*models.Interval, error) {
	query := `
		SELECT name, duration
		FROM intervals
	`
	rows, err := r.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	intervals := []*models.Interval{}
	for rows.Next() {
		var interval models.Interval
		err := rows.Scan(&interval.Name, &interval.Duration)
		if err != nil {
			return nil, err
		}
		intervals = append(intervals, &interval)
	}
	return intervals, nil
}
