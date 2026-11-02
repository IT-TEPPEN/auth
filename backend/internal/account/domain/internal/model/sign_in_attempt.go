package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

// Origin は、サインインの試行の送り元。
type Origin struct {
	ip        string
	userAgent string
}

// NewOrigin は送り元を作る。
func NewOrigin(ip, userAgent string) Origin { return Origin{ip: ip, userAgent: userAgent} }

// SignInAttempt はサインインの試行の記録。
type SignInAttempt struct {
	// email は、入力されたままの値。存在しないメールアドレスや、形式が正しくない値も記録するので、
	// value.Email（正しい形式の値）にはしない。
	email         string
	succeeded     bool
	failureReason value.FailureReason
	origin        Origin
}

// SucceededAttempt は成功した試行。
func SucceededAttempt(email string, from Origin) SignInAttempt {
	return SignInAttempt{email: email, succeeded: true, origin: from}
}

// FailedAttempt は失敗した試行。
func FailedAttempt(email string, reason value.FailureReason, from Origin) SignInAttempt {
	return SignInAttempt{email: email, failureReason: reason, origin: from}
}

// Email は入力されたメールアドレス。
func (a SignInAttempt) Email() string { return a.email }

// Succeeded は成功したか。
func (a SignInAttempt) Succeeded() bool { return a.succeeded }

// FailureReason は失敗の理由（成功ならゼロ値）。
func (a SignInAttempt) FailureReason() value.FailureReason { return a.failureReason }

// IP は送り元の IP アドレス。
func (a SignInAttempt) IP() string { return a.origin.ip }

// UserAgent は送り元の User-Agent。
func (a SignInAttempt) UserAgent() string { return a.origin.userAgent }
