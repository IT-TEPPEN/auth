// Package port defines the ports of the site use cases (implemented in site/infra, the audit
// context and platform/database).
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

type TransactorPort interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// AuditLogPort records an event in the transaction in ctx, if any (ADR-012).
type AuditLogPort interface {
	Record(ctx context.Context, e audit.Event) error
}

// PageReaderPort reads the Open Graph metadata of a registered site's page. It takes a Site,
// not a URL, so only registered sites can be fetched. A page that cannot be read
// (network error, HTTP error status) is usecase.ErrPageUnavailable.
type PageReaderPort interface {
	OpenGraph(ctx context.Context, site *domain.Site) (domain.OpenGraph, error)
}
