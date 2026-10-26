// Package database は PostgreSQL への接続とマイグレーションを扱う。
package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect は PostgreSQL に接続する。
//
// コンテナを同時に起動したときに DB の準備が間に合わないことがあるため、
// timeout の間は接続を再試行する。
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
		log.Printf("データベースの準備を待っています: %v", err)
		time.Sleep(time.Second)
	}
}
