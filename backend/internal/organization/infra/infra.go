// Package infra is the public entry point of the organization context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/organization/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type Names = postgres.Names

func NewNames(db *database.DB) *Names { return postgres.NewNames(db) }
