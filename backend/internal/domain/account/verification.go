package account

import "time"

// メールアドレス検証用のコード
const (
	VerificationCodeLifetime  = 10 * time.Minute
	VerificationCodeMaxFailed = 3 // この回数間違えると、コードを作り直す
)

// VerificationCode は、メールアドレス検証用の 6 桁のコード。
type VerificationCode struct {
	AccountID   ID
	Code        string
	FailedCount int
	ExpiresAt   time.Time
}

// NewVerificationCode はコードを作る。code は 6 桁の数字。
func NewVerificationCode(id ID, code string, now time.Time) *VerificationCode {
	return &VerificationCode{AccountID: id, Code: code, ExpiresAt: now.Add(VerificationCodeLifetime)}
}

// CheckResult はコードを確かめた結果。
type CheckResult int

const (
	CodeVerified CheckResult = iota // 一致した
	CodeMismatch                    // 間違えた（失敗回数を数えた）
	CodeReissue                     // 間違えた回数が上限に達した。Reissue で作り直す
)

// Check は、入力されたコードを確かめる。期限切れのコードは、一致していても間違いとして数える。
func (c *VerificationCode) Check(input *string, now time.Time) CheckResult {
	if input != nil && *input == c.Code && now.Before(c.ExpiresAt) {
		return CodeVerified
	}
	c.FailedCount++
	if c.FailedCount < VerificationCodeMaxFailed {
		return CodeMismatch
	}
	return CodeReissue
}

// Reissue は、コードを作り直す（失敗回数と期限もやり直す）。
func (c *VerificationCode) Reissue(code string, now time.Time) {
	c.Code = code
	c.FailedCount = 0
	c.ExpiresAt = now.Add(VerificationCodeLifetime)
}
