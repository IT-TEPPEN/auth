package value

import "time"

const (
	VerificationCodeLifetime  = 10 * time.Minute
	VerificationCodeMaxFailed = 3 // the code is reissued after this many mistakes
)

// VerificationCode is the code mailed to confirm an address, with the mistakes made against it.
type VerificationCode struct {
	code        SixDigitCode
	failedCount int
	expiresAt   time.Time
}

func NewVerificationCode(code SixDigitCode, now time.Time) (VerificationCode, error) {
	if code.IsZero() {
		return VerificationCode{}, ErrInvalidSixDigitCode
	}
	return VerificationCode{code: code, expiresAt: now.Add(VerificationCodeLifetime)}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreVerificationCode(code SixDigitCode, failedCount int, expiresAt time.Time) VerificationCode {
	return VerificationCode{code: code, failedCount: failedCount, expiresAt: expiresAt}
}

func (c VerificationCode) Code() SixDigitCode { return c.code }

func (c VerificationCode) FailedCount() int { return c.failedCount }

func (c VerificationCode) ExpiresAt() time.Time { return c.expiresAt }

// Only the Code... values are valid.
type CheckResult struct{ value string }

var (
	CodeVerified = CheckResult{value: "verified"}
	CodeMismatch = CheckResult{value: "mismatch"} // failure counted
	CodeReissue  = CheckResult{value: "reissue"}  // too many failures; call Reissued
	// CodeMissing: no code was sent, which is not an attempt.
	CodeMissing = CheckResult{value: "missing"}
)

func (r CheckResult) String() string { return r.value }

// Check returns the result and the code with the mistake counted. An expired code is a mistake even
// if it matches.
func (c VerificationCode) Check(input *string, now time.Time) (CheckResult, VerificationCode) {
	if input == nil {
		return CodeMissing, c
	}
	if c.code.Matches(*input) && now.Before(c.expiresAt) {
		return CodeVerified, c
	}
	c.failedCount++
	if c.failedCount < VerificationCodeMaxFailed {
		return CodeMismatch, c
	}
	return CodeReissue, c
}

// Reissued is a new code in place of c, with no mistakes and a new expiry.
func (c VerificationCode) Reissued(code SixDigitCode, now time.Time) VerificationCode {
	return VerificationCode{code: code, expiresAt: now.Add(VerificationCodeLifetime)}
}
