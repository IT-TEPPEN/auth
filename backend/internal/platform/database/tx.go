package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier は、プールとトランザクションの共通部分。
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// DB はデータベース。各コンテキストのリポジトリは、WithinTx の中で呼ばれると、そのトランザクションを使う。
type DB struct {
	pool *pgxpool.Pool
}

// NewDB は DB を作る。
func NewDB(pool *pgxpool.Pool) *DB { return &DB{pool: pool} }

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
	_, err := db.Q(ctx).Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", name)
	return err
}

// Q は、トランザクションの中ならトランザクションを、そうでなければプールを返す。
func (db *DB) Q(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return db.pool
}

// UniqueViolation は、err が一意制約の違反なら、その制約の名前を返す。
func UniqueViolation(err error) (constraint string, ok bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName, true
	}
	return "", false
}
