// Package policy は、account のドメインのルールのうち、エンティティ 1 つに収まらないもの（ドメインサービス）をまとめる。
// import してよいのは value と model だけ。
package policy

// 連続失敗の回数
const (
	WarnAfterFailures = 3 // この回数続けて失敗すると、警告のメールを送る
	LockAfterFailures = 5 // この回数続けて失敗すると、アカウントをロックする
)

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
