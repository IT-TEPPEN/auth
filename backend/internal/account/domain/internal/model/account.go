package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// Account はアカウント（集約のルート）。
//
// 小さな型（資格情報・ロックの状態・ユーザー情報）を名前付きのフィールドで持ち、
// それぞれの決まりはその型が持つ。埋め込みは使わない。
type Account struct {
	id         value.ID
	credential credential
	lock       lockState
	admin      bool
	profile    *Profile // サインアップしただけの間は nil
}

// credential は、サインインに使う資格情報。
type credential struct {
	email         value.Email
	passwordHash  value.PasswordHash
	emailVerified bool
}

// lockState は、連続失敗によるロックの状態。
type lockState struct {
	locked   bool
	lockedAt *time.Time
}

// SignUp は、自分でサインアップしたアカウントを作る。メールアドレスは未検証。
func SignUp(id value.ID, email value.Email, hash value.PasswordHash) (*Account, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if hash.IsZero() {
		return nil, value.ErrInvalidPasswordHash
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: hash}}, nil
}

// CreateByAdmin は、管理者が作るアカウントを作る。メールアドレスは検証済みとし、
// パスワードは、案内のメールから設定するまで使えない値（unusable）にしておく。
func CreateByAdmin(id value.ID, email value.Email, unusable value.PasswordHash, profile *Profile) (*Account, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if unusable.IsZero() {
		return nil, value.ErrInvalidPasswordHash
	}
	if profile == nil {
		return nil, errors.New("ユーザー情報が必要です")
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: unusable, emailVerified: true}, profile: profile}, nil
}

// NewAdmin は、起動時に作る管理者を作る（メールアドレス検証済み、ユーザー情報は「admin」）。
func NewAdmin(id value.ID, email value.Email, hash value.PasswordHash) (*Account, error) {
	a, err := CreateByAdmin(id, email, hash, AdminProfile())
	if err != nil {
		return nil, err
	}
	a.admin = true
	return a, nil
}

// ID は ID を返す。
func (a *Account) ID() value.ID { return a.id }

// Email はメールアドレスを返す。
func (a *Account) Email() value.Email { return a.credential.email }

// EmailVerified は、メールアドレスを検証済みか。
func (a *Account) EmailVerified() bool { return a.credential.emailVerified }

// PasswordHash はパスワードのハッシュを返す。
func (a *Account) PasswordHash() value.PasswordHash { return a.credential.passwordHash }

// IsAdmin は管理者か。
func (a *Account) IsAdmin() bool { return a.admin }

// Profile はユーザー情報を返す。未登録なら nil。
func (a *Account) Profile() *Profile { return a.profile }

// Initialized は、ユーザー情報を登録済みか。
func (a *Account) Initialized() bool { return a.profile != nil }

// CanSignIn は、サインインできる状態か（ロックされていないか）。
func (a *Account) CanSignIn() bool { return !a.lock.locked }

// VerifyEmail は、メールアドレスを検証済みにする。
func (a *Account) VerifyEmail() { a.credential.emailVerified = true }

// ChangePassword はパスワードを変える。パスワードを変えるとロックは解除される（再設定でのロック解除）。
func (a *Account) ChangePassword(hash value.PasswordHash) error {
	if hash.IsZero() {
		return value.ErrInvalidPasswordHash
	}
	a.credential.passwordHash = hash
	a.lock.locked = false
	return nil
}

// Rehash は、同じパスワードを新しい方式のハッシュで持ち直す（ロックの状態は変えない）。
func (a *Account) Rehash(hash value.PasswordHash) error {
	if hash.IsZero() {
		return value.ErrInvalidPasswordHash
	}
	a.credential.passwordHash = hash
	return nil
}

// Lock はアカウントをロックする。
func (a *Account) Lock(now time.Time) {
	a.lock = lockState{locked: true, lockedAt: &now}
}

// AddAdminProfile は、ユーザー情報のないアカウントに管理者のユーザー情報を加え、管理者にする（起動時の処理）。
func (a *Account) AddAdminProfile() error {
	if a.profile != nil {
		return ErrProfileExists
	}
	a.profile = AdminProfile()
	a.admin = true
	return nil
}
