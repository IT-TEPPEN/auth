package appkey

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
)

// RFC 8037 appendix A.
const (
	publicJWK  = `{"kty":"OKP","crv":"Ed25519","x":"11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"}`
	privateJWK = `{"kty":"OKP","crv":"Ed25519","x":"11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo","d":"nWGxne_9WmC6hEr0kuwsxERJxWl7MmkZcDusAxyuf2A"}`
	thumbprint = "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"
)

func serve(t *testing.T, handler http.HandlerFunc) domain.AppURL {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return domain.RestoreAppURL(server.URL + "/expenses")
}

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }
}

func TestFetchFromTheAppsURL(t *testing.T) {
	var asked string
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.Method + " " + r.URL.String()
		answer(`{"keys":[`+publicJWK+`]}`)(w, r)
	})
	key, err := NewHTTPAppKeys(true).FetchFrom(context.Background(), url)
	if err != nil || key.Thumbprint() != thumbprint {
		t.Errorf("key = %+v, %v", key, err)
	}
	if asked != "GET /expenses/auth-setup/jwks.json" {
		t.Errorf("asked %s", asked)
	}
}

func TestNoKeyToUseUnderTheURL(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"not found": http.NotFound,
		// The target would answer with a key.
		"a redirect": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/key" {
				answer(`{"keys":[`+publicJWK+`]}`)(w, r)
				return
			}
			http.Redirect(w, r, "/key", http.StatusFound)
		},
		"not JSON":      answer("<html>"),
		"no key":        answer(`{"keys":[]}`),
		"two keys":      answer(`{"keys":[` + publicJWK + `,` + publicJWK + `]}`),
		"a private key": answer(`{"keys":[` + privateJWK + `]}`),
		"too long":      answer(`{"keys":[` + publicJWK + `]}` + strings.Repeat(" ", maxBytes)),
	} {
		if key, err := NewHTTPAppKeys(true).FetchFrom(context.Background(), serve(t, handler)); !errors.Is(err, clientapp.ErrAppKeyNotFetched) || !key.IsZero() {
			t.Errorf("%s: %+v, %v", name, key, err)
		}
	}
}

func TestTheAuthAppsOwnHostIsNotRequested(t *testing.T) {
	requested := false
	url := serve(t, func(http.ResponseWriter, *http.Request) { requested = true })
	byName := domain.RestoreAppURL(strings.Replace(url.String(), "127.0.0.1", "localhost", 1))
	for _, u := range []domain.AppURL{url, byName} {
		if _, err := NewHTTPAppKeys(false).FetchFrom(context.Background(), u); !errors.Is(err, clientapp.ErrAppKeyNotFetched) || requested {
			t.Errorf("%s: %v, requested %v", u, err, requested)
		}
	}
}

func TestAllowedAddresses(t *testing.T) {
	for address, want := range map[string]bool{
		"10.0.0.5": true, "192.168.1.2": true, "203.0.113.1": true, "fd00::1": true,
		"127.0.0.1": false, "::1": false, "::ffff:127.0.0.1": false, "0.0.0.0": false, "::": false,
		"169.254.169.254": false, "169.254.170.2": false, "::ffff:169.254.169.254": false, "fe80::1%eth0": false, "fd00:ec2::254": false, "224.0.0.1": false,
	} {
		if got := allowed(netip.MustParseAddr(address), false); got != want {
			t.Errorf("%s = %v", address, got)
		}
	}
	if !allowed(netip.MustParseAddr("127.0.0.1"), true) || allowed(netip.MustParseAddr("169.254.169.254"), true) {
		t.Error("development allows loopback only")
	}
}

func TestReadAPastedKey(t *testing.T) {
	if key, err := NewHTTPAppKeys(false).Read(context.Background(), publicJWK); err != nil || key.Thumbprint() != thumbprint {
		t.Errorf("key = %+v, %v", key, err)
	}
	for _, pasted := range []string{privateJWK, "", "x"} {
		if _, err := NewHTTPAppKeys(false).Read(context.Background(), pasted); !errors.Is(err, domain.ErrInvalidPublicKey) {
			t.Errorf("%q: %v", pasted, err)
		}
	}
}
