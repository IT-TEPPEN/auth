// Package repository は、session のリポジトリのインターフェースをまとめる（実装は session/infra）。
// import してよいのは model だけ。
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
)

// Repository はリフレッシュセッションを保存する。
type Repository interface {
	Save(ctx context.Context, s model.RefreshSession) error
	Exists(ctx context.Context, id model.AccountID, key, audience string) (bool, error)
	Delete(ctx context.Context, id model.AccountID, key, audience string) error
}
