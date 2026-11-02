// Package domain は、account コンテキスト（サインインする人のアカウント）のドメインの、外に公開する入り口。
//
// 中身は domain/internal の下にあり、Go の internal の決まりで、domain の外からは直接 import できない。
// ほかの層（app・infra・httpapi）は、このファイルで公開したものだけを使う。
//
//	internal/value         値オブジェクトと入力の誤り（ID、Email、Password、ハッシュ、社員番号、氏名、PHS 番号、組織の ID、
//	                       検証コード、トークンの値と用途、サインインの失敗の理由）
//	internal/model         エンティティと部品（Account、Profile、検証コード、パスワード設定用トークン、サインインの試行）
//	internal/policy        ドメインのルール（連続失敗の判定）
//	internal/notification  知らせの文面
//	internal/repository    リポジトリのインターフェース
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/notification"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/policy"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// ---- 値オブジェクト（internal/value） ----

type (
	ID                   = value.ID
	Email                = value.Email
	Password             = value.Password
	PasswordHash         = value.PasswordHash
	EmployeeNum          = value.EmployeeNum
	PersonName           = value.PersonName
	PhsNumber            = value.PhsNumber
	OrganizationID       = value.OrganizationID
	SixDigitCode         = value.SixDigitCode
	TokenSecret          = value.TokenSecret
	PasswordTokenPurpose = value.PasswordTokenPurpose
	FailureReason        = value.FailureReason
)

// パスワード設定用のトークンの用途
var (
	PurposeNewUser        = value.PurposeNewUser
	PurposeResetPassword  = value.PurposeResetPassword
	PurposeSetNewPassword = value.PurposeSetNewPassword
)

// サインインの失敗の理由
var (
	FailureEmailNotFound     = value.FailureEmailNotFound
	FailurePasswordIncorrect = value.FailurePasswordIncorrect
	FailureLocked            = value.FailureLocked
)

// NewID は、外から受け取った ID を確かめる。
func NewID(v int64) (ID, error) { return value.NewID(v) }

// NewEmail は、メールアドレスを確かめて正規化する。
func NewEmail(s string) (Email, error) { return value.NewEmail(s) }

// NewPassword は、パスワードの文字数を確かめる。
func NewPassword(s string) (Password, error) { return value.NewPassword(s) }

// NewPasswordHash は、ハッシュの形式を確かめる（ハッシュを作る infra が使う）。
func NewPasswordHash(s string) (PasswordHash, error) { return value.NewPasswordHash(s) }

// NewOrganizationID は、所属組織の ID を確かめる。
func NewOrganizationID(v int64) (OrganizationID, error) { return value.NewOrganizationID(v) }

// NewSixDigitCode は、6 桁の数字かを確かめる。
func NewSixDigitCode(s string) (SixDigitCode, error) { return value.NewSixDigitCode(s) }

// NewTokenSecret は、トークンの値を確かめる（空は不可）。
func NewTokenSecret(s string) (TokenSecret, error) { return value.NewTokenSecret(s) }

// ParsePasswordTokenPurpose は、保存されている値から用途を読む。
func ParsePasswordTokenPurpose(s string) (PasswordTokenPurpose, error) {
	return value.ParsePasswordTokenPurpose(s)
}

// LinkPurposes は、メールのリンクのコードとして受け付ける用途。
func LinkPurposes() []PasswordTokenPurpose { return value.LinkPurposes() }

// ---- 入力の誤り（internal/value） ----

type (
	ValidationError = value.ValidationError
	FieldViolation  = value.FieldViolation
	Kind            = value.Kind
)

const (
	KindMissing  = value.KindMissing
	KindTooShort = value.KindTooShort
	KindTooLong  = value.KindTooLong
	KindInvalid  = value.KindInvalid
)

// ---- エンティティ（internal/model） ----

type (
	Account          = model.Account
	Profile          = model.Profile
	ProfileInput     = model.ProfileInput
	NewUserInput     = model.NewUserInput
	VerificationCode = model.VerificationCode
	CheckResult      = model.CheckResult

	PasswordToken = model.PasswordToken

	SignInAttempt = model.SignInAttempt
	Origin        = model.Origin
)

const (
	CodeVerified = model.CodeVerified
	CodeMismatch = model.CodeMismatch
	CodeReissue  = model.CodeReissue
)

// エラー
var (
	ErrInvalidID            = value.ErrInvalidID
	ErrInvalidPasswordHash  = value.ErrInvalidPasswordHash
	ErrInvalidSixDigitCode  = value.ErrInvalidSixDigitCode
	ErrInvalidTokenSecret   = value.ErrInvalidTokenSecret
	ErrDuplicateEmail       = model.ErrDuplicateEmail
	ErrDuplicateEmployeeNum = model.ErrDuplicateEmployeeNum
	ErrProfileExists        = model.ErrProfileExists
)

// SignUp は、自分でサインアップしたアカウントを作る。
func SignUp(id ID, email Email, hash PasswordHash) (*Account, error) {
	return model.SignUp(id, email, hash)
}

// CreateByAdmin は、管理者が作るアカウントを作る。
func CreateByAdmin(id ID, email Email, unusable PasswordHash, p *Profile) (*Account, error) {
	return model.CreateByAdmin(id, email, unusable, p)
}

// NewAdmin は、起動時に作る管理者を作る。
func NewAdmin(id ID, email Email, hash PasswordHash) (*Account, error) {
	return model.NewAdmin(id, email, hash)
}

// ValidateSignUp は、サインアップの入力を確かめる。
func ValidateSignUp(email, password string) (Email, Password, error) {
	return model.ValidateSignUp(email, password)
}

// ValidateNewUser は、管理者が作るユーザーの入力を確かめる。
func ValidateNewUser(in NewUserInput) (Email, *Profile, error) { return model.ValidateNewUser(in) }

// ValidateNewPassword は、新しいパスワードを確かめる。
func ValidateNewPassword(s *string) (Password, error) { return model.ValidateNewPassword(s) }

// NewVerificationCode は、メールアドレス検証用のコードを作る。
func NewVerificationCode(id ID, code SixDigitCode, now time.Time) (*VerificationCode, error) {
	return model.NewVerificationCode(id, code, now)
}

// NewPasswordToken は、パスワード設定用のトークンを作る。
func NewPasswordToken(id ID, purpose PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	return model.NewPasswordToken(id, purpose, now)
}

// NewOrigin は、サインインの試行の送り元を作る。
func NewOrigin(ip, userAgent string) Origin { return model.NewOrigin(ip, userAgent) }

// SucceededAttempt は成功した試行。
func SucceededAttempt(email string, from Origin) SignInAttempt {
	return model.SucceededAttempt(email, from)
}

// FailedAttempt は失敗した試行。
func FailedAttempt(email string, reason FailureReason, from Origin) SignInAttempt {
	return model.FailedAttempt(email, reason, from)
}

// ---- 保存と復元（infra 用。Restore... を呼んでよいのは account/infra だけ） ----

type (
	AccountSnapshot = model.AccountSnapshot
	ProfileSnapshot = model.ProfileSnapshot
)

// RestoreID は、保存済みの値から ID を作り直す。
func RestoreID(v int64) ID { return value.RestoreID(v) }

// RestoreSixDigitCode は、保存済みの値から検証コードの値を作り直す。
func RestoreSixDigitCode(s string) SixDigitCode { return value.RestoreSixDigitCode(s) }

// RestoreAccount は、保存済みの値からアカウントを作り直す。
func RestoreAccount(s AccountSnapshot) *Account { return model.RestoreAccount(s) }

// RestoreVerificationCode は、保存済みの値から検証コードを作り直す。
func RestoreVerificationCode(id ID, code SixDigitCode, failedCount int, expiresAt time.Time) *VerificationCode {
	return model.RestoreVerificationCode(id, code, failedCount, expiresAt)
}

// RestorePasswordToken は、保存済みの値からパスワード設定用のトークンを作り直す。
func RestorePasswordToken(id ID, purpose PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return model.RestorePasswordToken(id, purpose, expiresAt)
}

// ---- ドメインのルール（internal/policy） ----

type FailureVerdict = policy.FailureVerdict

const LockAfterFailures = policy.LockAfterFailures

// JudgeFailures は、連続失敗に対して、警告やロックが必要かを判定する。
func JudgeFailures(recent []bool) FailureVerdict { return policy.JudgeFailures(recent) }

// ---- 知らせ（internal/notification） ----

type Notification = notification.Notification

// ConsecutiveFailureWarning は、3 回続けてサインインに失敗したときの知らせ。
func ConsecutiveFailureWarning(to Email) Notification {
	return notification.ConsecutiveFailureWarning(to)
}

// AccountLocked は、アカウントをロックしたときの知らせ。
func AccountLocked(to Email) Notification { return notification.AccountLocked(to) }

// NewUserCreated は、管理者がユーザーを作ったときの、パスワード設定の案内。
func NewUserCreated(to Email, link string) Notification { return notification.NewUserCreated(to, link) }

// PasswordResetRequested は、パスワード再設定の案内。
func PasswordResetRequested(to Email, link string) Notification {
	return notification.PasswordResetRequested(to, link)
}

// VerificationCodeIssued は、メールアドレス検証用のコードの知らせ。
func VerificationCodeIssued(to Email, code SixDigitCode) Notification {
	return notification.VerificationCodeIssued(to, code)
}

// PasswordSetupLink は、パスワード設定ページのリンク。
func PasswordSetupLink(host, code string) string { return notification.PasswordSetupLink(host, code) }

// ---- リポジトリ（internal/repository） ----

type (
	Repository        = repository.Repository
	SignInAttempts    = repository.SignInAttempts
	PasswordTokens    = repository.PasswordTokens
	VerificationCodes = repository.VerificationCodes
)
