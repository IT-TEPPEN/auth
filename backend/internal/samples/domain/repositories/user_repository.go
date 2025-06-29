// Package repositories contains repository interfaces for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package repositories

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/samples/domain/entities"
)

// UserRepository defines the interface for user data access
// ユーザーデータアクセスのインターフェースを定義
type UserRepository interface {
	// FindByID retrieves a user by their ID
	// IDによってユーザーを取得
	FindByID(ctx context.Context, id string) (*entities.User, error)

	// FindByEmail retrieves a user by their email address
	// メールアドレスによってユーザーを取得
	FindByEmail(ctx context.Context, email string) (*entities.User, error)

	// Save persists a user entity
	// ユーザーエンティティを永続化
	Save(ctx context.Context, user *entities.User) error

	// Delete removes a user by their ID
	// IDによってユーザーを削除
	Delete(ctx context.Context, id string) error

	// List retrieves users with pagination
	// ページネーション付きでユーザーのリストを取得
	List(ctx context.Context, offset, limit int) ([]*entities.User, error)
}
