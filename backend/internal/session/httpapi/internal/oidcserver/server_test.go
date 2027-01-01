package oidcserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// keyRings reads no key, or fails with err.
type keyRings struct{ err error }

func (r keyRings) LoadKeyRing(context.Context, domain.KeyPurpose) (*domain.KeyRing, error) {
	return &domain.KeyRing{}, r.err
}

func (keyRings) Update(context.Context, domain.KeyPurpose, time.Time, func(context.Context, *domain.KeyRing, domain.NewKeyPair) error) error {
	return errors.New("not used")
}

const issuer = "https://auth.example.internal"

func serve(t *testing.T, repository keyRings, path string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	return serveWith(Usecases{GetStandardJWKSUsecase: app.NewGetStandardJWKSUsecase(app.GetStandardJWKSDeps{SigningKeyRepository: repository})}, path)
}

func serveWith(usecases Usecases, path string) *httptest.ResponseRecorder {
	router := gin.New()
	s := New(usecases, issuer, false, "sign_in")
	wellKnown := router.Group("/.well-known")
	s.RegisterJWKS(wellKnown)
	s.RegisterDiscovery(wellKnown)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

// Before the first key the JWKS is an empty list, which other applications cache for an hour.
func TestJWKSWithoutKeys(t *testing.T) {
	w := serve(t, keyRings{}, JWKSPath)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if got := strings.TrimSpace(w.Body.String()); got != `{"keys":[]}` {
		t.Errorf("body %s", got)
	}
	if got := w.Header().Get("Cache-Control"); got != publicCache {
		t.Errorf("Cache-Control %q", got)
	}
}

// An unreadable database is an error, not an empty list that other applications would cache and
// then refuse every token (ADR-021 §7). The cause stays in the log, out of the answer.
func TestJWKSWhenTheKeysCannotBeRead(t *testing.T) {
	w := serve(t, keyRings{err: errors.New("dial tcp 10.0.0.5:5432: connection refused")}, JWKSPath)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "10.0.0.5") {
		t.Errorf("the cause leaked: %s", w.Body)
	}
	var body struct{ Error string }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error != "server_error" {
		t.Errorf("body %s", w.Body)
	}
	if w.Header().Get("Cache-Control") == publicCache {
		t.Error("an error is cached")
	}
}

func TestDiscovery(t *testing.T) {
	w := serve(t, keyRings{}, DiscoveryPath)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if got := w.Header().Get("Cache-Control"); got != publicCache {
		t.Errorf("Cache-Control %q", got)
	}
	var d map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"issuer":                 issuer,
		"authorization_endpoint": issuer + "/oauth2/authorize",
		"token_endpoint":         issuer + "/oauth2/token",
		"userinfo_endpoint":      issuer + "/oauth2/userinfo",
		"end_session_endpoint":   issuer + "/oauth2/logout",
		"jwks_uri":               issuer + "/.well-known/jwks.json",
	} {
		if d[name] != want {
			t.Errorf("%s = %v, want %s", name, d[name], want)
		}
	}
	for name, want := range map[string][]string{
		// Only the code flow, and PKCE only with S256 (ADR-010 §2).
		"response_types_supported":                         {"code"},
		"grant_types_supported":                            {"authorization_code", "refresh_token", "urn:ietf:params:oauth:grant-type:token-exchange", "urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"code_challenge_methods_supported":                 {"S256"},
		"subject_types_supported":                          {"public"},
		"id_token_signing_alg_values_supported":            {"RS256"},
		"token_endpoint_auth_methods_supported":            {"client_secret_basic", "client_secret_post", "private_key_jwt", "none"},
		"token_endpoint_auth_signing_alg_values_supported": {"RS256", "ES256", "EdDSA"},
		"scopes_supported":                                 domain.SupportedScopes(),
	} {
		if got := stringList(d[name]); !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	// What the library could serve but this server does not (ADR-010 §5).
	for _, name := range []string{"introspection_endpoint", "revocation_endpoint", "device_authorization_endpoint", "registration_endpoint"} {
		if _, ok := d[name]; ok {
			t.Errorf("%s advertised", name)
		}
	}
	if d["request_uri_parameter_supported"] != false {
		t.Errorf("request_uri_parameter_supported = %v", d["request_uri_parameter_supported"])
	}
}

func TestDiscoveryOfIntrospection(t *testing.T) {
	w := serveWith(Usecases{IntrospectTemporaryTokenUsecase: app.NewIntrospectTemporaryTokenUsecase(app.IntrospectTemporaryTokenDeps{})}, DiscoveryPath)
	var d map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d["introspection_endpoint"] != issuer+"/oauth2/introspect" || !slices.Equal(stringList(d["introspection_endpoint_auth_methods_supported"]), []string{"private_key_jwt"}) ||
		!slices.Equal(stringList(d["introspection_endpoint_auth_signing_alg_values_supported"]), []string{"RS256", "ES256", "EdDSA"}) {
		t.Errorf("discovery = %v", d)
	}
}

// Only the registered paths reach the library: not its health checks, nor the routes still to come.
func TestOnlyRegisteredPaths(t *testing.T) {
	for _, path := range []string{"/healthz", "/ready", "/oauth2/authorize", "/oauth2/token"} {
		if w := serve(t, keyRings{}, path); w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d", path, w.Code)
		}
	}
}

func stringList(v any) []string {
	list, _ := v.([]any)
	out := make([]string, 0, len(list))
	for _, x := range list {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out
}
