package domain

// サインインの失敗の理由（記録する値は Python 版と同じ）
const (
	FailureEmailNotFound     = "email not found"
	FailurePasswordIncorrect = "incorrect password"
	FailureLocked            = "account locked"
)

// 連続失敗の回数
const (
	WarnAfterFailures = 3 // この回数続けて失敗すると、警告のメールを送る
	LockAfterFailures = 5 // この回数続けて失敗すると、アカウントをロックする
)

// Origin は、サインインの試行の送り元。
type Origin struct {
	ip        string
	userAgent string
}

// NewOrigin は送り元を作る。
func NewOrigin(ip, userAgent string) Origin { return Origin{ip: ip, userAgent: userAgent} }

// SignInAttempt はサインインの試行の記録。
type SignInAttempt struct {
	email         string // 入力されたままの値（存在しないメールアドレスも記録する）
	succeeded     bool
	failureReason string
	origin        Origin
}

// SucceededAttempt は成功した試行。
func SucceededAttempt(email string, from Origin) SignInAttempt {
	return SignInAttempt{email: email, succeeded: true, origin: from}
}

// FailedAttempt は失敗した試行。
func FailedAttempt(email, reason string, from Origin) SignInAttempt {
	return SignInAttempt{email: email, failureReason: reason, origin: from}
}

// Email は入力されたメールアドレス。
func (a SignInAttempt) Email() string { return a.email }

// Succeeded は成功したか。
func (a SignInAttempt) Succeeded() bool { return a.succeeded }

// FailureReason は失敗の理由（成功なら空）。
func (a SignInAttempt) FailureReason() string { return a.failureReason }

// IP は送り元の IP アドレス。
func (a SignInAttempt) IP() string { return a.origin.ip }

// UserAgent は送り元の User-Agent。
func (a SignInAttempt) UserAgent() string { return a.origin.userAgent }

// FailureVerdict は、連続失敗に対して行うこと。
type FailureVerdict struct {
	Warn bool // 警告のメールを送る
	Lock bool // ロックしてメールを送る
}

// JudgeFailures は、パスワードを間違えた直後に、直近の試行（新しい順、今回の失敗を含む）から、
// 警告やロックが必要かを判定する。
//
// 警告は、ちょうど 3 回続けて失敗したときに 1 度だけ送る。ロックは 5 回続けて失敗したとき。
func JudgeFailures(recent []bool) FailureVerdict {
	failedFirst := func(n int) bool {
		if len(recent) < n {
			return false
		}
		for _, ok := range recent[:n] {
			if ok {
				return false
			}
		}
		return true
	}
	return FailureVerdict{
		Warn: failedFirst(WarnAfterFailures) && (len(recent) == WarnAfterFailures || recent[WarnAfterFailures]),
		Lock: failedFirst(LockAfterFailures),
	}
}
