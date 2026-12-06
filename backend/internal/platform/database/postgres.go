// Package database handles PostgreSQL connections, migrations and transactions.
package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect retries until timeout because the database may start after the server.
func Connect(ctx context.Context, databaseURL string, timeout time.Duration) (*pgxpool.Pool, error) {
	if databaseURL == "" {
		return nil, errors.New("データベースの接続先が設定されていません（DB_PG_HOST などを設定してください）")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("データベースの接続先が正しくありません: %w", err)
	}

	deadline := time.Now().Add(timeout)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return pool, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			pool.Close()
			return nil, fmt.Errorf("データベースに接続できません: %w", err)
		}
		slog.InfoContext(ctx, "データベースの準備を待っています", slog.Any("error", err))
		time.Sleep(time.Second)
	}
}
