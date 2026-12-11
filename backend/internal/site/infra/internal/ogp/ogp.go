// Package ogp reads Open Graph metadata from web pages over HTTP.
package ogp

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

const (
	// requestTimeout matches REQUEST_TIMEOUT_SECONDS in the Python version.
	requestTimeout = 5 * time.Second
	// maxPageBytes stops reading huge pages; the Python version reads the whole body.
	maxPageBytes = 2 << 20
)

type OGPPageReader struct{ client *http.Client }

var _ app.PageReaderPort = (*OGPPageReader)(nil)

// NewOGPPageReader follows redirects like Python's requests (net/http stops after 10).
func NewOGPPageReader() *OGPPageReader {
	return &OGPPageReader{client: &http.Client{Timeout: requestTimeout}}
}

func (r *OGPPageReader) OpenGraph(ctx context.Context, site *domain.Site) (_ domain.OpenGraph, err error) {
	defer derrors.Wrap(&err, "site.OGPPageReader.OpenGraph")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, site.URL().String(), nil)
	if err != nil {
		return domain.OpenGraph{}, app.ErrPageUnavailable
	}
	res, err := r.client.Do(req)
	if err != nil {
		return domain.OpenGraph{}, app.ErrPageUnavailable
	}
	defer res.Body.Close()
	// requests' response.ok: any status below 400.
	if res.StatusCode >= http.StatusBadRequest {
		return domain.OpenGraph{}, app.ErrPageUnavailable
	}
	return parse(io.LimitReader(res.Body, maxPageBytes)), nil
}

// parse reads <meta property="og:..." content="..."> anywhere in the page. As in the Python version
// (BeautifulSoup), a later tag overrides an earlier one with the same property.
func parse(r io.Reader) domain.OpenGraph {
	var og domain.OpenGraph
	fields := map[string]**string{
		"og:title": &og.Title, "og:description": &og.Description, "og:image": &og.Image, "og:site_name": &og.SiteName,
	}
	z := html.NewTokenizer(r)
	for {
		switch z.Next() {
		case html.ErrorToken:
			return og
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data != "meta" {
				continue
			}
			var property, content string
			hasContent := false
			for _, a := range t.Attr {
				switch strings.ToLower(a.Key) {
				case "property":
					property = a.Val
				case "content":
					content, hasContent = a.Val, true
				}
			}
			if field, ok := fields[property]; ok && hasContent {
				v := content
				*field = &v
			}
		}
	}
}
