package account

import "context"

// Repository はアカウントを保存する。
type Repository interface {
	// FindByEmail は、メールアドレスが完全に一致するアカウントを返す。なければ nil。
	FindByEmail(ctx context.Context, email string) (*Account, error)
	// FindByID はアカウントを返す。なければ nil。
	FindByID(ctx context.Context, id ID) (*Account, error)
	// Create は新しいアカウント（とユーザー情報）を保存し、ID を付ける。
	// 重複は ErrDuplicateEmail / ErrDuplicateEmployeeNum。
	Create(ctx context.Context, a *Account) error
	// Update はアカウントの状態（メールアドレスの検証、パスワード、ロック、管理者）を保存する。
	Update(ctx context.Context, a *Account) error
	// AddProfile は、ユーザー情報のないアカウントにユーザー情報を加える。
	AddProfile(ctx context.Context, id ID, p *Profile) error
}

// SignInAttempts はサインインの試行を記録する。
type SignInAttempts interface {
	Record(ctx context.Context, a SignInAttempt) error
	// RecentResults は、そのメールアドレスの直近の試行が成功したかを、新しい順に返す。
	RecentResults(ctx context.Context, email string, limit int) ([]bool, error)
}

// PasswordTokens は、パスワード設定用のトークンを、値（秘密）と結びつけて保存する。
type PasswordTokens interface {
	Save(ctx context.Context, secret string, t PasswordToken) error
	// Find は、期限内で、用途が purposes のいずれかのトークンを返す。なければ nil。
	Find(ctx context.Context, secret string, purposes ...PasswordTokenPurpose) (*PasswordToken, error)
	Delete(ctx context.Context, secret string) error
}

// VerificationCodes は、メールアドレス検証用のコードを保存する（1 アカウントに 1 つ）。
type VerificationCodes interface {
	Find(ctx context.Context, id ID) (*VerificationCode, error)
	Save(ctx context.Context, c *VerificationCode) error
}

// PasswordHasher は、パスワードのハッシュを作り、照合する。
type PasswordHasher interface {
	Hash(p Password) (PasswordHash, error)
	// Verify は、平文がハッシュと一致するかを返す。needsRehash が true なら、Hash で作り直して保存し直す。
	Verify(hash PasswordHash, plain string) (ok, needsRehash bool, err error)
}
