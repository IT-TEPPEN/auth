package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

type txState struct {
	tx          pgx.Tx
	afterCommit []func()
}

// DB lets repositories use the current transaction when called inside WithinTx.
type DB struct {
	pool *pgxpool.Pool
}

func NewDB(pool *pgxpool.Pool) *DB { return &DB{pool: pool} }

// WithinTx reuses the transaction if ctx already has one.
func (db *DB) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*txState); ok {
		return fn(ctx)
	}
	st := &txState{}
	err := pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		st.tx = tx
		return fn(context.WithValue(ctx, txKey{}, st))
	})
	if err != nil {
		return err
	}
	for _, f := range st.afterCommit {
		f()
	}
	return nil
}

// AfterCommit runs f once the transaction in ctx commits, and never if it rolls back. Outside a
// transaction, f runs at once.
func (db *DB) AfterCommit(ctx context.Context, f func()) {
	if st, ok := ctx.Value(txKey{}).(*txState); ok {
		st.afterCommit = append(st.afterCommit, f)
		return
	}
	f()
}

// Lock takes an exclusive lock on name until the transaction ends. Use inside WithinTx.
func (db *DB) Lock(ctx context.Context, name string) error {
	_, err := db.Q(ctx).Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", name)
	return err
}

// LockShared is Lock, but shared: its holders wait only for an exclusive one, and it for them.
func (db *DB) LockShared(ctx context.Context, name string) error {
	_, err := db.Q(ctx).Exec(ctx, "SELECT pg_advisory_xact_lock_shared(hashtext($1))", name)
	return err
}

func (db *DB) Q(ctx context.Context) Querier {
	if st, ok := ctx.Value(txKey{}).(*txState); ok {
		return st.tx
	}
	return db.pool
}

// ForeignKeyViolation reports a row that a foreign key refers to, or one that refers to nothing.
func ForeignKeyViolation(err error) (constraint string, ok bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return pgErr.ConstraintName, true
	}
	return "", false
}

func UniqueViolation(err error) (constraint string, ok bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName, true
	}
	return "", false
}
