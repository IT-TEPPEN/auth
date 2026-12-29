// Package infra is the public entry point of the vault context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/alert"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/downstream"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/setting"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/sshkey"
)

type (
	PostgresItemRepository = postgres.PostgresItemRepository
	CryptoSSHKeyChecker    = sshkey.CryptoSSHKeyChecker
	FixedExpiryNotice      = setting.FixedExpiryNotice
	LogExpiryAlert         = alert.LogExpiryAlert
	LogRotationAlert       = alert.LogRotationAlert
	PostgresDailyJobs      = postgres.PostgresDailyJobs
	PostgresPasswords      = downstream.PostgresPasswords
)

func NewLogExpiryAlert() *LogExpiryAlert { return alert.NewLogExpiryAlert() }

func NewLogRotationAlert() *LogRotationAlert { return alert.NewLogRotationAlert() }

func NewPostgresDailyJobs(db *database.DB) *PostgresDailyJobs {
	return postgres.NewPostgresDailyJobs(db)
}

// NewPostgresPasswords: loopback allows databases on the auth app's own host, for development.
func NewPostgresPasswords(loopback bool) *PostgresPasswords {
	return downstream.NewPostgresPasswords(loopback)
}

func NewFixedExpiryNotice() *FixedExpiryNotice { return setting.NewFixedExpiryNotice() }

func NewCryptoSSHKeyChecker() *CryptoSSHKeyChecker { return sshkey.NewCryptoSSHKeyChecker() }

func NewPostgresItemRepository(db *database.DB, envelope *kms.Envelope, auditLog audit.Log) *PostgresItemRepository {
	return postgres.NewPostgresItemRepository(db, envelope, auditLog)
}
