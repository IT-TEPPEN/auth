package value

import (
	"errors"
	"regexp"
)

// ErrInvalidTokenSecret は、空のトークンの値。
var ErrInvalidTokenSecret = errors.New("トークンの値が正しくありません")

// TokenSecret は、パスワード設定用のトークンの値（メールのリンクに入れる秘密）。保存するときはハッシュにする。
type TokenSecret struct{ value string }

// NewTokenSecret は値を確かめて作る（空は不可）。
func NewTokenSecret(s string) (TokenSecret, error) {
	if s == "" {
		return TokenSecret{}, ErrInvalidTokenSecret
	}
	return TokenSecret{value: s}, nil
}

// String は値を返す。
func (t TokenSecret) String() string { return t.value }

// ErrInvalidSixDigitCode は、6 桁の数字でないコード。
var ErrInvalidSixDigitCode = errors.New("コードは 6 桁の数字です")

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// SixDigitCode は、メールアドレス検証用の 6 桁の数字。
type SixDigitCode struct{ value string }

// NewSixDigitCode は、6 桁の数字かを確かめて作る。
func NewSixDigitCode(s string) (SixDigitCode, error) {
	if !sixDigits.MatchString(s) {
		return SixDigitCode{}, ErrInvalidSixDigitCode
	}
	return SixDigitCode{value: s}, nil
}

// RestoreSixDigitCode は、保存済みの値から作り直す。値は確かめない（Python 版から移したコードを含む）。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestoreSixDigitCode(s string) SixDigitCode { return SixDigitCode{value: s} }

// String は値を返す。
func (c SixDigitCode) String() string { return c.value }

// IsZero は、ゼロ値（空）か。
func (c SixDigitCode) IsZero() bool { return c.value == "" }

// Matches は、入力がこのコードと一致するか。
func (c SixDigitCode) Matches(input string) bool { return !c.IsZero() && input == c.value }
