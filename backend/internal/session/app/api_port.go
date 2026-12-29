package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// APIPort reads the APIs of the client context.
type APIPort interface {
	// IDOf returns "" if no API has the identifier.
	IDOf(ctx context.Context, identifier string) (string, error)
	// Describe shows a person what scopes let an app do: every scope of scopes, in the words of the
	// API's owners.
	Describe(ctx context.Context, scopes domain.APIScopes) ([]DescribedAPI, error)
}

type DescribedAPI struct {
	ID     string
	Name   string // the ID if the API is gone
	Scopes []DescribedScope
}

type DescribedScope struct {
	Name        string
	Description string // may be empty
}
