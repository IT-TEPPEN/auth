package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

const (
	VerificationCodeLifetime  = 10 * time.Minute
	VerificationCodeMaxFailed = 3 // the code is reissued after this many mistakes
)

// VerificationCode is identified by its account: an account has at most one code.
type VerificationCode struct {
	accountID   value.ID
	code        value.SixDigitCode
	failedCount int
	expiresAt   time.Time
}

func NewVerificationCode(id value.ID, code value.SixDigitCode, now time.Time) (*VerificationCode, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if code.IsZero() {
		return nil, value.ErrInvalidSixDigitCode
	}
	return &VerificationCode{accountID: id, code: code, expiresAt: now.Add(VerificationCodeLifetime)}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreVerificationCode(id value.ID, code value.SixDigitCode, failedCount int, expiresAt time.Time) *VerificationCode {
	return &VerificationCode{accountID: id, code: code, failedCount: failedCount, expiresAt: expiresAt}
}

func (c *VerificationCode) ID() value.ID { return c.accountID }

func (c *VerificationCode) Code() value.SixDigitCode { return c.code }

func (c *VerificationCode) FailedCount() int { return c.failedCount }

func (c *VerificationCode) ExpiresAt() time.Time { return c.expiresAt }

type CheckResult int

const (
	CodeVerified CheckResult = iota
	CodeMismatch             // failure counted
	CodeReissue              // too many failures; call Reissue
	// CodeMissing: no code was sent. It is not an attempt, as in the Python version (which fails
	// before checking).
	CodeMissing
)

// Check counts an expired code as a mistake even if it matches.
func (c *VerificationCode) Check(input *string, now time.Time) CheckResult {
	if input == nil {
		return CodeMissing
	}
	if c.code.Matches(*input) && now.Before(c.expiresAt) {
		return CodeVerified
	}
	c.failedCount++
	if c.failedCount < VerificationCodeMaxFailed {
		return CodeMismatch
	}
	return CodeReissue
}

// Reissue also resets the failure count and the expiry.
func (c *VerificationCode) Reissue(code value.SixDigitCode, now time.Time) {
	c.code = code
	c.failedCount = 0
	c.expiresAt = now.Add(VerificationCodeLifetime)
}
