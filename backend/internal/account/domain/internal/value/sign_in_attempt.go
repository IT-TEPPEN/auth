package value

type Origin struct {
	ip        string
	userAgent string
}

func NewOrigin(ip, userAgent string) Origin { return Origin{ip: ip, userAgent: userAgent} }

type SignInAttempt struct {
	// email is the raw input, not Email: unknown and malformed addresses are recorded too.
	email         string
	succeeded     bool
	failureReason FailureReason
	origin        Origin
}

func SucceededAttempt(email string, from Origin) SignInAttempt {
	return SignInAttempt{email: email, succeeded: true, origin: from}
}

func FailedAttempt(email string, reason FailureReason, from Origin) SignInAttempt {
	return SignInAttempt{email: email, failureReason: reason, origin: from}
}

func (a SignInAttempt) Email() string { return a.email }

func (a SignInAttempt) Succeeded() bool { return a.succeeded }

func (a SignInAttempt) FailureReason() FailureReason { return a.failureReason }

func (a SignInAttempt) IP() string { return a.origin.ip }

func (a SignInAttempt) UserAgent() string { return a.origin.userAgent }
