// Package port defines the ports of the site use cases (implemented in site/infra).
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// PageReaderPort reads the Open Graph metadata of a registered site's page. It takes a Site,
// not a URL, so only registered sites can be fetched. A page that cannot be read
// (network error, HTTP error status) is usecase.ErrPageUnavailable.
type PageReaderPort interface {
	OpenGraph(ctx context.Context, site *domain.Site) (domain.OpenGraph, error)
}
