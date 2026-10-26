// Package store は、ドメインのリポジトリを PostgreSQL で実装する。
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
)

// querier は、プールとトランザクションの共通部分。
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// DB はデータベース。リポジトリは、WithinTx の中で呼ばれるとそのトランザクションを使う。
type DB struct {
	pool *pgxpool.Pool
}

// New は DB を作る。
func New(pool *pgxpool.Pool) *DB { return &DB{pool: pool} }

// WithinTx は fn を 1 つのトランザクションで実行する。fn がエラーを返せば取り消す。
// すでにトランザクションの中なら、そのトランザクションを使う。
func (db *DB) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// Lock は、トランザクションが終わるまで name の排他ロックを取る（WithinTx の中で使う）。
func (db *DB) Lock(ctx context.Context, name string) error {
	_, err := db.q(ctx).Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", name)
	return err
}

func (db *DB) q(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return db.pool
}

func uniqueError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return account.ErrDuplicateEmail
		case "user_profiles_employee_num_key":
			return account.ErrDuplicateEmployeeNum
		}
	}
	return err
}
