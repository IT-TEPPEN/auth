// Package policy holds account rules that do not fit in a single entity.
// It may import only value and model.
package policy

const (
	WarnAfterFailures = 3 // send a warning email
	LockAfterFailures = 5 // lock the account
)

type FailureVerdict struct {
	Warn bool
	Lock bool
}

// JudgeFailures is called right after a wrong password. recent lists the latest results,
// newest first, including this failure. The warning is sent once, at exactly 3 failures in a row.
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
