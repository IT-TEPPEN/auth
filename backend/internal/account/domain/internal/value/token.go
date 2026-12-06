package value

import (
	"errors"
	"regexp"
)

var ErrInvalidTokenSecret = errors.New("トークンの値が正しくありません")

// TokenSecret is the secret in the email link. Only its hash is stored.
type TokenSecret struct{ value string }

func NewTokenSecret(s string) (TokenSecret, error) {
	if s == "" {
		return TokenSecret{}, ErrInvalidTokenSecret
	}
	return TokenSecret{value: s}, nil
}

func (t TokenSecret) Reveal() string { return t.value }

func (t TokenSecret) IsZero() bool { return t.value == "" }

var ErrInvalidSixDigitCode = errors.New("コードは 6 桁の数字です")

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

type SixDigitCode struct{ value string }

func NewSixDigitCode(s string) (SixDigitCode, error) {
	if !sixDigits.MatchString(s) {
		return SixDigitCode{}, ErrInvalidSixDigitCode
	}
	return SixDigitCode{value: s}, nil
}

// Codes migrated from the Python version are not validated. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSixDigitCode(s string) SixDigitCode { return SixDigitCode{value: s} }

func (c SixDigitCode) Reveal() string { return c.value }

func (c SixDigitCode) IsZero() bool { return c.value == "" }

func (c SixDigitCode) Matches(input string) bool { return !c.IsZero() && input == c.value }
