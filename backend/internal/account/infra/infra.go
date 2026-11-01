// Package infra は、account コンテキストのインフラ層（リポジトリとポートの実装）の、外に公開する入り口。
//
// 中身は infra/internal の下にあり、外部の仕組みごとに分ける（中どうしは import しない）。
//
//	internal/postgres  リポジトリ（users・user_profiles・sign_in_attempts・password_tokens・email_verification_codes）
//	internal/password  パスワードのハッシュ（argon2id と、Python 版から移したパスワード）
//	internal/mail      知らせのメール送信
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/account/infra/internal/mail"
	"github.com/IT-TEPPEN/auth/internal/account/infra/internal/password"
	"github.com/IT-TEPPEN/auth/internal/account/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	platformmail "github.com/IT-TEPPEN/auth/internal/platform/mail"
)

// ---- リポジトリ（internal/postgres） ----

type (
	Accounts          = postgres.Accounts
	SignInAttempts    = postgres.SignInAttempts
	PasswordTokens    = postgres.PasswordTokens
	VerificationCodes = postgres.VerificationCodes
)

// NewAccounts はアカウントのリポジトリを作る。
func NewAccounts(db *database.DB) *Accounts { return postgres.NewAccounts(db) }

// NewSignInAttempts はサインインの試行のリポジトリを作る。
func NewSignInAttempts(db *database.DB) *SignInAttempts { return postgres.NewSignInAttempts(db) }

// NewPasswordTokens はパスワード設定用トークンのリポジトリを作る。
func NewPasswordTokens(db *database.DB) *PasswordTokens { return postgres.NewPasswordTokens(db) }

// NewVerificationCodes は検証コードのリポジトリを作る。
func NewVerificationCodes(db *database.DB) *VerificationCodes {
	return postgres.NewVerificationCodes(db)
}

// ---- パスワード（internal/password） ----

// Hasher は app.PasswordHasher の実装。
type Hasher = password.Hasher

// Legacy は、Python 版の salt とハッシュを、保存する形式にする（データ移行で使う）。
func Legacy(salt, sha256Hex string) string { return password.Legacy(salt, sha256Hex) }

// Verify は、保存したハッシュと平文を照合する（データ移行の確認で使う）。
func Verify(encoded, plain string) (ok, needsRehash bool, err error) {
	return password.Verify(encoded, plain)
}

// ---- メール（internal/mail） ----

// MailNotifier は app.Notifier の実装。
type MailNotifier = mail.MailNotifier

// NewMailNotifier は MailNotifier を作る。
func NewMailNotifier(sender *platformmail.SMTPSender) *MailNotifier {
	return mail.NewMailNotifier(sender)
}
