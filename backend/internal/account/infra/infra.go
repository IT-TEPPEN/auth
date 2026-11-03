// Package infra is the public entry point of the account context's infrastructure layer.
// Packages under infra/internal do not import each other.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/account/infra/internal/mail"
	"github.com/IT-TEPPEN/auth/internal/account/infra/internal/password"
	"github.com/IT-TEPPEN/auth/internal/account/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	platformmail "github.com/IT-TEPPEN/auth/internal/platform/mail"
)

// Repositories (internal/postgres)

type (
	Accounts          = postgres.Accounts
	SignInAttempts    = postgres.SignInAttempts
	PasswordTokens    = postgres.PasswordTokens
	VerificationCodes = postgres.VerificationCodes
)

func NewAccounts(db *database.DB) *Accounts { return postgres.NewAccounts(db) }

func NewSignInAttempts(db *database.DB) *SignInAttempts { return postgres.NewSignInAttempts(db) }

func NewPasswordTokens(db *database.DB) *PasswordTokens { return postgres.NewPasswordTokens(db) }

func NewVerificationCodes(db *database.DB) *VerificationCodes {
	return postgres.NewVerificationCodes(db)
}

// Passwords (internal/password)

type Hasher = password.Hasher

// Legacy converts a Python version salt and hash into the stored format (used by the data migration).
func Legacy(salt, sha256Hex string) string { return password.Legacy(salt, sha256Hex) }

// Verify is used by the data migration check.
func Verify(encoded, plain string) (ok, needsRehash bool, err error) {
	return password.Verify(encoded, plain)
}

// Email (internal/mail)

type MailNotifier = mail.MailNotifier

func NewMailNotifier(sender *platformmail.SMTPSender) *MailNotifier {
	return mail.NewMailNotifier(sender)
}
