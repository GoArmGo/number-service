package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrNoRows = errors.New("no rows")

type NumberRepository interface {
	// Insert value and return full sorted list in one transaction (atomic from client's POV)
	InsertAndGetAllSorted(ctx context.Context, value int) ([]int, error)
	// Get all sorted (read-only)
	GetAllSorted(ctx context.Context) ([]int, error)
}

type PostgresNumberRepository struct {
	DB *sql.DB
}

func NewPostgresNumberRepository(db *sql.DB) *PostgresNumberRepository {
	return &PostgresNumberRepository{DB: db}
}

func (r *PostgresNumberRepository) InsertAndGetAllSorted(ctx context.Context, value int) ([]int, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	// ensure rollback if not committed
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "INSERT INTO numbers(value) VALUES($1)", value)
	if err != nil {
		return nil, err
	}

	rows, err := tx.QueryContext(ctx, "SELECT value FROM numbers ORDER BY value ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return res, nil
}

func (r *PostgresNumberRepository) GetAllSorted(ctx context.Context) ([]int, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT value FROM numbers ORDER BY value ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, ErrNoRows
	}
	return res, nil
}

func (r *PostgresNumberRepository) SaveNumber(ctx context.Context, value int) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO numbers(value) VALUES($1)", value)
	if err != nil {
		return fmt.Errorf("failed to insert number: %w", err)
	}
	return nil
}
