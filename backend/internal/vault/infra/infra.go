// Package infra is the public entry point of the vault context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/setting"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/sshkey"
)

type (
	PostgresItemRepository = postgres.PostgresItemRepository
	AuditLogWriter         = postgres.AuditLogWriter
	CryptoSSHKeyChecker    = sshkey.CryptoSSHKeyChecker
	FixedExpiryNotice      = setting.FixedExpiryNotice
)

func NewFixedExpiryNotice() *FixedExpiryNotice { return setting.NewFixedExpiryNotice() }

func NewCryptoSSHKeyChecker() *CryptoSSHKeyChecker { return sshkey.NewCryptoSSHKeyChecker() }

func NewPostgresItemRepository(db *database.DB, envelope *kms.Envelope, auditLog AuditLogWriter) *PostgresItemRepository {
	return postgres.NewPostgresItemRepository(db, envelope, auditLog)
}
