// Package app は、account コンテキストのユースケース（サインアップ、サインイン、パスワード再設定、
// メールアドレス検証、ユーザー作成、起動時の管理者作成）をまとめる。
//
// 業務のルールは domain にあり、ここでは、それらを組み合わせて、保存・通知・トランザクションを扱う。
// トークンの発行は session コンテキストの役目なので、ここでは扱わない。
package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
)

// Transactor は、複数の保存を 1 つのトランザクションにまとめる。
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Locker は、トランザクションの間、名前つきの排他ロックを取る。
type Locker interface {
	Lock(ctx context.Context, name string) error
}

// PasswordHasher は、パスワードのハッシュを作り、照合する。
type PasswordHasher interface {
	Hash(p domain.Password) (domain.PasswordHash, error)
	// Verify は、平文がハッシュと一致するかを返す。needsRehash が true なら、Hash で作り直して保存し直す。
	Verify(hash domain.PasswordHash, plain string) (ok, needsRehash bool, err error)
}

// Notifier は、アカウントの持ち主に知らせ（メール）を送る。
type Notifier interface {
	Notify(ctx context.Context, n domain.Notification) error
}
