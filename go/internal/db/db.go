// Package db owns the PostgreSQL connection pool, the transaction helper (the Go stand-in for
// Spring's @Transactional) and the schema/seed scripts shared with the Java application.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier is satisfied by both *pgxpool.Pool and pgx.Tx, so repositories work inside or outside a transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Open connects to PostgreSQL, retrying until the database accepts connections or the timeout expires.
func Open(ctx context.Context, url string, timeout time.Duration) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(timeout)
	for {
		err = pool.Ping(ctx)
		if err == nil {
			return pool, nil
		}
		if time.Now().After(deadline) {
			pool.Close()
			return nil, fmt.Errorf("database not reachable: %w", err)
		}
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// TxBeginner is implemented by *pgxpool.Pool.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// InTx runs fn in a transaction: commit when fn returns nil, roll back on error or panic.
func InTx(ctx context.Context, b TxBeginner, fn func(q Querier) error) (err error) {
	tx, err := b.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// IntegrityViolation wraps a PostgreSQL data error (SQLSTATE class 22, e.g. value too long) or integrity
// constraint error (class 23: not-null, foreign key, unique, check). Hibernate and Spring translate both
// classes into DataIntegrityViolationException.
type IntegrityViolation struct{ Err *pgconn.PgError }

func (e *IntegrityViolation) Error() string { return "data integrity violation: " + e.Err.Message }
func (e *IntegrityViolation) Unwrap() error { return e.Err }

// Classify converts driver errors into domain errors understood by the API layer.
func Classify(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && len(pgErr.Code) == 5 && (pgErr.Code[:2] == "22" || pgErr.Code[:2] == "23") {
		return &IntegrityViolation{Err: pgErr}
	}
	return err
}
