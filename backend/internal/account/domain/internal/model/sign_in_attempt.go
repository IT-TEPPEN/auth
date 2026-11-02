package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

type Origin struct {
	ip        string
	userAgent string
}

func NewOrigin(ip, userAgent string) Origin { return Origin{ip: ip, userAgent: userAgent} }

type SignInAttempt struct {
	// email is the raw input, not value.Email: unknown and malformed addresses are recorded too.
	email         string
	succeeded     bool
	failureReason value.FailureReason
	origin        Origin
}

func SucceededAttempt(email string, from Origin) SignInAttempt {
	return SignInAttempt{email: email, succeeded: true, origin: from}
}

func FailedAttempt(email string, reason value.FailureReason, from Origin) SignInAttempt {
	return SignInAttempt{email: email, failureReason: reason, origin: from}
}

func (a SignInAttempt) Email() string { return a.email }

func (a SignInAttempt) Succeeded() bool { return a.succeeded }

func (a SignInAttempt) FailureReason() value.FailureReason { return a.failureReason }

func (a SignInAttempt) IP() string { return a.origin.ip }

func (a SignInAttempt) UserAgent() string { return a.origin.userAgent }
