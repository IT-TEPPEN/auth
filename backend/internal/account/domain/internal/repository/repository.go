// Package repository は、account のリポジトリのインターフェースをまとめる（実装は account/infra）。
// import してよいのは value と model だけ。
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// Repository はアカウントを保存する。
type Repository interface {
	// NextID は、新しいアカウントの ID を払い出す。エンティティは、払い出した ID で作る。
	NextID(ctx context.Context) (value.ID, error)
	// FindByEmail は、メールアドレスが完全に一致するアカウントを返す。なければ nil。
	FindByEmail(ctx context.Context, email string) (*model.Account, error)
	// FindByID はアカウントを返す。なければ nil。
	FindByID(ctx context.Context, id value.ID) (*model.Account, error)
	// Create は新しいアカウント（とユーザー情報）を保存する。
	// 重複は model.ErrDuplicateEmail / model.ErrDuplicateEmployeeNum。
	Create(ctx context.Context, a *model.Account) error
	// Update はアカウントの状態（メールアドレスの検証、パスワード、ロック、管理者、ユーザー情報の追加）を保存する。
	Update(ctx context.Context, a *model.Account) error
}

// SignInAttempts はサインインの試行を記録する。
type SignInAttempts interface {
	Record(ctx context.Context, a model.SignInAttempt) error
	// RecentResults は、そのメールアドレスの直近の試行が成功したかを、新しい順に返す。
	RecentResults(ctx context.Context, email string, limit int) ([]bool, error)
}

// PasswordTokens は、パスワード設定用のトークンを、値（秘密）と結びつけて保存する。
type PasswordTokens interface {
	Save(ctx context.Context, secret value.TokenSecret, t model.PasswordToken) error
	// Find は、期限内で、用途が purposes のいずれかのトークンを返す。なければ nil。
	Find(ctx context.Context, secret value.TokenSecret, purposes ...value.PasswordTokenPurpose) (*model.PasswordToken, error)
	Delete(ctx context.Context, secret value.TokenSecret) error
}

// VerificationCodes は、メールアドレス検証用のコードを保存する（1 アカウントに 1 つ）。
type VerificationCodes interface {
	Find(ctx context.Context, id value.ID) (*model.VerificationCode, error)
	Save(ctx context.Context, c *model.VerificationCode) error
}
