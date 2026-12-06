package value

import "errors"

const (
	PasswordMinLength = 8
	PasswordMaxLength = 50
)

// Password is plain text and is never stored.
type Password struct{ value string }

func NewPassword(s string) (Password, error) {
	if err := checkLength(s, PasswordMinLength, PasswordMaxLength); err != nil {
		return Password{}, err
	}
	return Password{value: s}, nil
}

// Plain is only for hashing.
func (p Password) Reveal() string { return p.value }

var ErrInvalidPasswordHash = errors.New("パスワードのハッシュの形式が正しくありません")

// PasswordHash includes its scheme, e.g. $argon2id$... or $legacy-sha256$...
type PasswordHash struct{ value string }

func NewPasswordHash(s string) (PasswordHash, error) {
	if len(s) < 2 || s[0] != '$' {
		return PasswordHash{}, ErrInvalidPasswordHash
	}
	return PasswordHash{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestorePasswordHash(s string) PasswordHash { return PasswordHash{value: s} }

func (h PasswordHash) Reveal() string { return h.value }

func (h PasswordHash) IsZero() bool { return h.value == "" }
