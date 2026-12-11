package ogp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

const page = `<html><head>
<meta property="og:title" content="first">
<meta property="og:title" content="タイトル">
<meta property="og:description" content="説明">
<meta property="og:image" content="https://example.com/a.png" />
<meta property="og:type" content="website">
<meta name="description" content="not og">
</head><body></body></html>`

func TestParse(t *testing.T) {
	og := parse(strings.NewReader(page))
	if og.Title == nil || *og.Title != "タイトル" || og.Description == nil || *og.Description != "説明" ||
		og.Image == nil || *og.Image != "https://example.com/a.png" || og.SiteName != nil {
		t.Errorf("og = %+v", og)
	}
}

func site(t *testing.T, raw string) *domain.Site {
	t.Helper()
	u, err := domain.NewURL(raw)
	if err != nil {
		t.Fatal(err)
	}
	return domain.RestoreSite(domain.RestoreID(1), u)
}

func TestOpenGraph(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(page))
	}))
	defer srv.Close()
	reader := NewOGPPageReader()

	og, err := reader.OpenGraph(context.Background(), site(t, srv.URL+"/ok"))
	if err != nil || og.Title == nil {
		t.Errorf("ok: %+v, %v", og, err)
	}
	if _, err := reader.OpenGraph(context.Background(), site(t, srv.URL+"/missing")); !errors.Is(err, app.ErrPageUnavailable) {
		t.Errorf("404: %v", err)
	}
	if _, err := reader.OpenGraph(context.Background(), site(t, "http://no-such-host.invalid/")); !errors.Is(err, app.ErrPageUnavailable) {
		t.Errorf("unreachable: %v", err)
	}
}
