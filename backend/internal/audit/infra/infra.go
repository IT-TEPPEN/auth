// Package infra is the public entry point of the audit context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/audit/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	Writer = postgres.Writer
	Reader = postgres.Reader
)

func NewWriter(db *database.DB) *Writer { return postgres.NewWriter(db) }

func NewReader(db *database.DB) *Reader { return postgres.NewReader(db) }
