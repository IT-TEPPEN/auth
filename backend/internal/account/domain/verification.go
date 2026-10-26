package domain

import "time"

// メールアドレス検証用のコード
const (
	VerificationCodeLifetime  = 10 * time.Minute
	VerificationCodeMaxFailed = 3 // この回数間違えると、コードを作り直す
)

// VerificationCode は、メールアドレス検証用の 6 桁のコード。
type VerificationCode struct {
	accountID   ID
	code        string
	failedCount int
	expiresAt   time.Time
}

// NewVerificationCode はコードを作る。code は 6 桁の数字。
func NewVerificationCode(id ID, code string, now time.Time) (*VerificationCode, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}
	return &VerificationCode{accountID: id, code: code, expiresAt: now.Add(VerificationCodeLifetime)}, nil
}

// RestoreVerificationCode は、保存済みの値から作り直す。呼んでよいのは、このコンテキストの infra だけ。
func RestoreVerificationCode(id ID, code string, failedCount int, expiresAt time.Time) *VerificationCode {
	return &VerificationCode{accountID: id, code: code, failedCount: failedCount, expiresAt: expiresAt}
}

// AccountID はアカウントの ID。
func (c *VerificationCode) AccountID() ID { return c.accountID }

// Code はコード。
func (c *VerificationCode) Code() string { return c.code }

// FailedCount は、間違えた回数。
func (c *VerificationCode) FailedCount() int { return c.failedCount }

// ExpiresAt は期限。
func (c *VerificationCode) ExpiresAt() time.Time { return c.expiresAt }

// CheckResult はコードを確かめた結果。
type CheckResult int

const (
	CodeVerified CheckResult = iota // 一致した
	CodeMismatch                    // 間違えた（失敗回数を数えた）
	CodeReissue                     // 間違えた回数が上限に達した。Reissue で作り直す
)

// Check は、入力されたコードを確かめる。期限切れのコードは、一致していても間違いとして数える。
func (c *VerificationCode) Check(input *string, now time.Time) CheckResult {
	if input != nil && *input == c.code && now.Before(c.expiresAt) {
		return CodeVerified
	}
	c.failedCount++
	if c.failedCount < VerificationCodeMaxFailed {
		return CodeMismatch
	}
	return CodeReissue
}

// Reissue は、コードを作り直す（失敗回数と期限もやり直す）。
func (c *VerificationCode) Reissue(code string, now time.Time) {
	c.code = code
	c.failedCount = 0
	c.expiresAt = now.Add(VerificationCodeLifetime)
}
