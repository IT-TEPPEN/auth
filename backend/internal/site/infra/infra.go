// Package infra is the public entry point of the site context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/site/infra/internal/ogp"
	"github.com/IT-TEPPEN/auth/internal/site/infra/internal/postgres"
)

type (
	PostgresSiteRepository = postgres.PostgresSiteRepository
	OGPPageReader          = ogp.OGPPageReader
)

func NewPostgresSiteRepository(db *database.DB, auditLog audit.Log) *PostgresSiteRepository {
	return postgres.NewPostgresSiteRepository(db, auditLog)
}

func NewOGPPageReader() *OGPPageReader { return ogp.NewOGPPageReader() }
