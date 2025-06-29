// Package entities contains domain entities for demonstration purposes.
// このパッケージはサンプル実装であり、実際のプロダクションコードではありません。
// This package is a sample implementation and not intended for production use.
// TODO: プロダクション準備時に削除すること / Remove when preparing for production

package entities

import (
	"errors"
	"time"
)

// User represents a user in the authentication system
// ユーザーエンティティ - 認証システムのユーザーを表現
type User struct {
	ID        string
	Email     string
	Username  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser creates a new User entity with validation
// 新しいユーザーエンティティを作成（バリデーション付き）
func NewUser(email, username string) (*User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	if username == "" {
		return nil, errors.New("username is required")
	}

	now := time.Now()
	return &User{
		Email:     email,
		Username:  username,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// UpdateEmail updates the user's email address
// ユーザーのメールアドレスを更新
func (u *User) UpdateEmail(newEmail string) error {
	if newEmail == "" {
		return errors.New("email cannot be empty")
	}
	u.Email = newEmail
	u.UpdatedAt = time.Now()
	return nil
}

// IsValid checks if the user entity is in a valid state
// ユーザーエンティティが有効な状態かをチェック
func (u *User) IsValid() error {
	if u.Email == "" {
		return errors.New("user email is required")
	}
	if u.Username == "" {
		return errors.New("user username is required")
	}
	return nil
}
