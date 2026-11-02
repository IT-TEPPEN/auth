package value

import "errors"

// パスワードの文字数
const (
	PasswordMinLength = 8
	PasswordMaxLength = 50
)

// Password は、文字数の決まりを満たした、平文のパスワード。保存はしない。
type Password struct{ value string }

// NewPassword は、パスワードの文字数を確かめる。
func NewPassword(s string) (Password, error) {
	if err := checkLength(s, PasswordMinLength, PasswordMaxLength); err != nil {
		return Password{}, err
	}
	return Password{value: s}, nil
}

// Plain は平文を返す（ハッシュを作るときだけ使う）。
func (p Password) Plain() string { return p.value }

// ErrInvalidPasswordHash は、方式を含まない（$ で始まらない）ハッシュ。
var ErrInvalidPasswordHash = errors.New("パスワードのハッシュの形式が正しくありません")

// PasswordHash は、保存するパスワードのハッシュ。方式を含む文字列（例: $argon2id$...、$legacy-sha256$...）。
type PasswordHash struct{ value string }

// NewPasswordHash は、ハッシュの形式（$ で始まり、方式を含む）を確かめて作る。ハッシュを作る側（infra）が使う。
func NewPasswordHash(s string) (PasswordHash, error) {
	if len(s) < 2 || s[0] != '$' {
		return PasswordHash{}, ErrInvalidPasswordHash
	}
	return PasswordHash{value: s}, nil
}

// RestorePasswordHash は、保存済みの値から作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestorePasswordHash(s string) PasswordHash { return PasswordHash{value: s} }

// String は値を返す。
func (h PasswordHash) String() string { return h.value }

// IsZero は、ゼロ値（空）か。
func (h PasswordHash) IsZero() bool { return h.value == "" }
