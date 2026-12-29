package teppenauth

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

// How people sign in is tested through HTTP in clients/contract. This is what it cannot reach there.

var settings = signInSettings{
	IssuerURL:    "https://auth.example.com",
	AppID:        "app-3Fq9LmT2",
	ClientSecret: "secret",
	AppURL:       "https://orders.example.com",
}

func ask(handler http.Handler, path string, headers ...string) *http.Response {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w.Result()
}

func TestAnAppOnHTTPSKeepsItsCookiesToItself(t *testing.T) {
	mux := http.NewServeMux()
	newAuth(t, Options{SessionStore: brokenStore{}}).AddRoutes(mux)

	res := ask(mux, "/auth/sign-in")

	want := regexp.MustCompile(
		`^__Host-teppen_auth_app-3Fq9LmT2_[\w-]{16}=[\w-]+; Path=/; Max-Age=600; HttpOnly; Secure; SameSite=Lax$`)
	if got := res.Header.Get("Set-Cookie"); !want.MatchString(got) {
		t.Errorf("Set-Cookie = %q", got)
	}
}

func TestTheURLOfTheApp(t *testing.T) {
	wrong := []string{"orders.example.com", "https://orders.example.com/", "ftp://orders.example.com", "https://x?a=1", "https://", ""}
	for _, appURL := range wrong {
		s := settings
		s.AppURL = appURL
		if _, err := newSignIn(s, brokenStore{}, nil); err == nil {
			t.Errorf("%q is taken", appURL)
		}
	}
	for appURL, want := range map[string]string{
		"https://Orders.example.com:443": "https://orders.example.com",
		"http://orders.example.com:8080": "http://orders.example.com:8080",
	} {
		if got, err := originOf(appURL); got != want {
			t.Errorf("originOf(%q) = %q, %v", appURL, got, err)
		}
	}
}
