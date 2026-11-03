// Package infra is the public entry point of the site context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/site/infra/internal/ogp"
	"github.com/IT-TEPPEN/auth/internal/site/infra/internal/postgres"
)

type (
	Sites      = postgres.Sites
	PageReader = ogp.Reader
)

func NewSites(db *database.DB) *Sites { return postgres.NewSites(db) }

func NewPageReader() *PageReader { return ogp.NewReader() }
