// Package store は、PostgreSQL への読み書きをまとめる。
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// 一意制約の違反
var (
	ErrDuplicateEmail       = errors.New("メールアドレスが重複しています")
	ErrDuplicateEmployeeNum = errors.New("社員番号が重複しています")
)

// User はアカウント。
type User struct {
	ID            int64
	Email         string
	EmailVerified bool
	PasswordHash  string
	IsAdmin       bool
	IsLocked      bool
}

// Profile はユーザー情報。
type Profile struct {
	EmployeeNum string
	LastName    string
	FirstName   string
	PhsNumber   *string
}

// TokenSubject は、アクセストークンに入れるユーザーの情報。
type TokenSubject struct {
	ID          int64
	Email       string
	Validated   bool
	HasProfile  bool
	EmployeeNum string
	LastName    string
	FirstName   string
	PhsNumber   *string
	IsAdmin     bool
	OrgID       *int64
	OrgName     string
	OrgFullName string
}

// SignInAttempt はサインインの試行。
type SignInAttempt struct {
	Email         string
	Succeeded     bool
	FailureReason string
	IP            string
	UserAgent     string
}

// ValidationCode はメールアドレス検証用のコード。
type ValidationCode struct {
	UserID      int64
	Code        string
	FailedCount int
	ExpiresAt   time.Time
}

// Auth は認証に関するデータを読み書きする。
type Auth struct {
	pool *pgxpool.Pool
}

// NewAuth は Auth を作る。
func NewAuth(pool *pgxpool.Pool) *Auth { return &Auth{pool: pool} }

const userColumns = "id, email, email_verified, password_hash, is_admin, is_locked"

func scanUser(row pgx.Row) (*User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.EmailVerified, &u.PasswordHash, &u.IsAdmin, &u.IsLocked)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindUserByEmail は、メールアドレスが完全に一致するアカウントを返す。なければ nil。
func (s *Auth) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE email = $1", email))
}

// FindUserByID はアカウントを返す。なければ nil。
func (s *Auth) FindUserByID(ctx context.Context, id int64) (*User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", id))
}

// CreateUser はアカウントを作る。
func (s *Auth) CreateUser(ctx context.Context, email, passwordHash string, verified bool) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (email, email_verified, password_hash) VALUES ($1, $2, $3) RETURNING id`,
		email, verified, passwordHash).Scan(&id)
	return id, uniqueError(err)
}

// CreateUserWithProfile は、アカウントとユーザー情報を 1 つのトランザクションで作る。
func (s *Auth) CreateUserWithProfile(ctx context.Context, email, passwordHash string, verified bool, p Profile) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO users (email, email_verified, password_hash) VALUES ($1, $2, $3) RETURNING id`,
			email, verified, passwordHash).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO user_profiles (user_id, employee_num, last_name, first_name, phs_number)
			 VALUES ($1, $2, $3, $4, $5)`, id, p.EmployeeNum, p.LastName, p.FirstName, p.PhsNumber)
		return err
	})
	return id, uniqueError(err)
}

// UpdatePassword はパスワードを変える。unlock が true ならロックも解除する。
func (s *Auth) UpdatePassword(ctx context.Context, id int64, passwordHash string, unlock bool) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE users SET password_hash = $2, is_locked = CASE WHEN $3 THEN false ELSE is_locked END, updated_at = now()
		  WHERE id = $1`, id, passwordHash, unlock)
	return err
}

// SetEmailVerified は、メールアドレスを検証済みにする。
func (s *Auth) SetEmailVerified(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, "UPDATE users SET email_verified = true, updated_at = now() WHERE id = $1", id)
	return err
}

// Lock はアカウントをロックする。
func (s *Auth) Lock(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, "UPDATE users SET is_locked = true, locked_at = now(), updated_at = now() WHERE id = $1", id)
	return err
}

// RecordSignInAttempt は、サインインの試行を記録する。
func (s *Auth) RecordSignInAttempt(ctx context.Context, a SignInAttempt) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sign_in_attempts (email, attempted_at, succeeded, failure_reason, ip_address, user_agent)
		 VALUES ($1, clock_timestamp(), $2, $3, $4, $5)`, a.Email, a.Succeeded, a.FailureReason, a.IP, a.UserAgent)
	return err
}

// RecentSignInResults は、そのメールアドレスの直近の試行が成功したかを、新しい順に返す。
func (s *Auth) RecentSignInResults(ctx context.Context, email string, limit int) ([]bool, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT succeeded FROM sign_in_attempts WHERE email = $1 ORDER BY attempted_at DESC, id DESC LIMIT $2`, email, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[bool])
}

// SavePasswordToken は、パスワード設定用のトークン（のハッシュ）を保存する。
func (s *Auth) SavePasswordToken(ctx context.Context, tokenHash string, userID int64, purpose string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO password_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)`,
		tokenHash, userID, purpose, expiresAt)
	return err
}

// FindPasswordToken は、期限内のトークンの持ち主を返す。なければ 0。
func (s *Auth) FindPasswordToken(ctx context.Context, tokenHash string, purposes []string) (int64, error) {
	var userID int64
	err := s.pool.QueryRow(ctx,
		`SELECT user_id FROM password_tokens WHERE token_hash = $1 AND purpose = ANY($2) AND expires_at > now()`,
		tokenHash, purposes).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return userID, err
}

// ExchangePasswordToken は、トークンを消し、代わりのトークンを保存する。
func (s *Auth) ExchangePasswordToken(ctx context.Context, oldHash, newHash string, userID int64, purpose string, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM password_tokens WHERE token_hash = $1", oldHash); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO password_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)`,
			newHash, userID, purpose, expiresAt)
		return err
	})
}

// ResetPassword は、パスワードを変えてロックを解除し、使ったトークンを消す。
func (s *Auth) ResetPassword(ctx context.Context, userID int64, passwordHash, tokenHash string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			"UPDATE users SET password_hash = $2, is_locked = false, updated_at = now() WHERE id = $1",
			userID, passwordHash); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM password_tokens WHERE token_hash = $1", tokenHash)
		return err
	})
}

// SaveRefreshSession は、有効なリフレッシュトークンを記録する。
func (s *Auth) SaveRefreshSession(ctx context.Context, userID int64, key, audience string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, session_key, audience, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, session_key, audience) DO UPDATE SET expires_at = EXCLUDED.expires_at, updated_at = now()`,
		userID, key, audience, expiresAt)
	return err
}

// RefreshSessionExists は、リフレッシュトークンが有効（記録されている）かを返す。
func (s *Auth) RefreshSessionExists(ctx context.Context, userID int64, key, audience string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3)`,
		userID, key, audience).Scan(&ok)
	return ok, err
}

// DeleteRefreshSession は、リフレッシュトークンを無効にする。
func (s *Auth) DeleteRefreshSession(ctx context.Context, userID int64, key, audience string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3`, userID, key, audience)
	return err
}

// DeleteExpiredSessions は、期限切れのリフレッシュトークンと一時トークンを消す。
func (s *Auth) DeleteExpiredSessions(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, "DELETE FROM refresh_sessions WHERE expires_at < now()"); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, "DELETE FROM temporary_tokens WHERE expires_at < now()")
	return err
}

// FindValidationCode は、メールアドレス検証用のコードを返す。なければ nil。
func (s *Auth) FindValidationCode(ctx context.Context, userID int64) (*ValidationCode, error) {
	v := ValidationCode{UserID: userID}
	err := s.pool.QueryRow(ctx,
		`SELECT code, failed_count, expires_at FROM email_verification_codes WHERE user_id = $1`, userID).
		Scan(&v.Code, &v.FailedCount, &v.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// SaveValidationCode は、メールアドレス検証用のコードを保存する（あれば置き換える）。
func (s *Auth) SaveValidationCode(ctx context.Context, v ValidationCode) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO email_verification_codes (user_id, code, failed_count, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET code = EXCLUDED.code, failed_count = EXCLUDED.failed_count,
		        expires_at = EXCLUDED.expires_at`,
		v.UserID, v.Code, v.FailedCount, v.ExpiresAt)
	return err
}

// TokenSubject は、アクセストークンに入れるユーザーの情報を返す。なければ nil。
func (s *Auth) TokenSubject(ctx context.Context, userID int64) (*TokenSubject, error) {
	var t TokenSubject
	var employeeNum, lastName, firstName, orgName *string
	err := s.pool.QueryRow(ctx, `
SELECT u.id, u.email, u.email_verified, u.is_admin,
       p.user_id IS NOT NULL, p.employee_num, p.last_name, p.first_name, p.phs_number,
       o.id, o.name
  FROM users u
  LEFT JOIN user_profiles p ON p.user_id = u.id
  LEFT JOIN organizations o ON o.id = p.organization_id
 WHERE u.id = $1`, userID).Scan(&t.ID, &t.Email, &t.Validated, &t.IsAdmin,
		&t.HasProfile, &employeeNum, &lastName, &firstName, &t.PhsNumber, &t.OrgID, &orgName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.EmployeeNum, t.LastName, t.FirstName = deref(employeeNum), deref(lastName), deref(firstName)
	if t.OrgID != nil {
		t.OrgName = deref(orgName)
		// 最上位から所属組織までの名前を空白でつなぐ（所属組織が削除済みなら空、Python 版と同じ）
		if err := s.pool.QueryRow(ctx, `
WITH RECURSIVE chain AS (
    SELECT id, name, parent_id, 0 AS layer FROM organizations WHERE id = $1 AND deleted_at IS NULL
    UNION
    SELECT o.id, o.name, o.parent_id, c.layer - 1 FROM organizations o JOIN chain c ON o.id = c.parent_id
)
SELECT COALESCE(string_agg(name, ' ' ORDER BY layer), '') FROM chain`, *t.OrgID).Scan(&t.OrgFullName); err != nil {
			return nil, err
		}
	}
	return &t, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func uniqueError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return ErrDuplicateEmail
		case "user_profiles_employee_num_key":
			return ErrDuplicateEmployeeNum
		}
	}
	return err
}
