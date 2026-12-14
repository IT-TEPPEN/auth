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
	PostgresAccountRepository       = postgres.PostgresAccountRepository
	PostgresSignInAttemptRepository = postgres.PostgresSignInAttemptRepository
	AuditLogWriter                  = postgres.AuditLogWriter
)

func NewPostgresAccountRepository(db *database.DB, auditLog AuditLogWriter) *PostgresAccountRepository {
	return postgres.NewPostgresAccountRepository(db, auditLog)
}

func NewPostgresSignInAttemptRepository(db *database.DB) *PostgresSignInAttemptRepository {
	return postgres.NewPostgresSignInAttemptRepository(db)
}

// Passwords (internal/password)

type Argon2PasswordHasher = password.Argon2PasswordHasher

// Legacy converts an imported salt and SHA-256 hash into the stored format. Accounts imported at the
// cutover keep that format until their next sign-in rehashes it.
func Legacy(salt, sha256Hex string) string { return password.Legacy(salt, sha256Hex) }

// Email (internal/mail)

type MailNotifier = mail.MailNotifier

func NewMailNotifier(sender platformmail.Sender) *MailNotifier {
	return mail.NewMailNotifier(sender)
}
