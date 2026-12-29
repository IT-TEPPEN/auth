package teppenauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

// How people sign in is tested through HTTP in clients/contract. This is what it cannot reach there.

var settings = Settings{
	IssuerURL:    "https://auth.example.com",
	AppID:        "app-3Fq9LmT2",
	ClientSecret: "secret",
	AppURL:       "https://orders.example.com",
}

type brokenStore struct{ err error }

func (s brokenStore) Read(context.Context, string) (string, bool, error)   { return "", false, s.err }
func (s brokenStore) Add(context.Context, string, string, time.Time) error { return s.err }
func (s brokenStore) Replace(context.Context, string, string, string) (bool, error) {
	return false, s.err
}
func (s brokenStore) Delete(context.Context, string) error { return s.err }

func newSignIn(t *testing.T, store SessionStore) *SignIn {
	t.Helper()
	signIn, err := NewSignIn(settings, store)
	if err != nil {
		t.Fatal(err)
	}
	return signIn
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
	newSignIn(t, brokenStore{}).AddRoutes(mux)

	res := ask(mux, "/auth/sign-in")

	want := regexp.MustCompile(
		`^__Host-teppen_auth_app-3Fq9LmT2_[\w-]{16}=[\w-]+; Path=/; Max-Age=600; HttpOnly; Secure; SameSite=Lax$`)
	if got := res.Header.Get("Set-Cookie"); !want.MatchString(got) {
		t.Errorf("Set-Cookie = %q", got)
	}
}

func TestAnAppThatAsksEverybodyToSignIn(t *testing.T) {
	signIn := newSignIn(t, brokenStore{})
	mux := http.NewServeMux()
	signIn.AddRoutes(mux)
	app := signIn.Require(mux)

	if got := ask(app, "/auth/sign-in").StatusCode; got != http.StatusSeeOther {
		t.Errorf("signing in = %d", got)
	}
	if got := ask(app, "/orders").StatusCode; got != http.StatusUnauthorized {
		t.Errorf("another path = %d", got)
	}
}

func TestComesBackToAPageUnderAPrefix(t *testing.T) {
	signIn := newSignIn(t, brokenStore{})
	orders := http.StripPrefix("/orders", signIn.Require(http.NotFoundHandler()))

	res := ask(orders, "/orders/today?page=2", "Accept", "text/html")

	want := "https://orders.example.com/auth/sign-in?" + url.Values{"return_to": {"/orders/today?page=2"}}.Encode()
	if got := res.Header.Get("Location"); got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
}

func TestDoesNotTellTheBrowserWhatIsWrongWithTheStore(t *testing.T) {
	signIn := newSignIn(t, brokenStore{errors.New("the store is down")})
	res := ask(signIn.Require(http.NotFoundHandler()), "/orders", "Cookie", "__Host-teppen_auth_app-3Fq9LmT2=x")

	body := new(strings.Builder)
	_ = res.Write(body)
	if res.StatusCode != http.StatusInternalServerError || strings.Contains(body.String(), "the store") {
		t.Errorf("answer = %s", body)
	}
}

func TestTheURLOfTheApp(t *testing.T) {
	wrong := []string{"orders.example.com", "https://orders.example.com/", "ftp://orders.example.com", "https://x?a=1", "https://", ""}
	for _, appURL := range wrong {
		s := settings
		s.AppURL = appURL
		if _, err := NewSignIn(s, brokenStore{}); err == nil {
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

func TestDoesNotStartWithAPartOfTheSettings(t *testing.T) {
	t.Setenv("AUTH_ISSUER_URL", "https://auth.example.com")
	t.Setenv("AUTH_API_IDENTIFIER", "")

	if _, err := APISettingsFromEnvironment(); err == nil || !strings.Contains(err.Error(), "AUTH_API_IDENTIFIER") {
		t.Errorf("err = %v", err)
	}
}

func TestNobodyIsKnownWithoutTheMiddleware(t *testing.T) {
	for name, from := range map[string]func(){
		"UserFrom":   func() { UserFrom(context.Background()) },
		"CallerFrom": func() { CallerFrom(context.Background()) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s returns somebody", name)
				}
			}()
			from()
		}()
	}
}
