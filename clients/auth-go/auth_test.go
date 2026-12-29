package teppenauth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Whom it lets in is tested through HTTP in clients/contract. This is what it cannot reach there.

type brokenStore struct{ err error }

func (s brokenStore) Read(context.Context, string) (string, bool, error)   { return "", false, s.err }
func (s brokenStore) Add(context.Context, string, string, time.Time) error { return s.err }
func (s brokenStore) Replace(context.Context, string, string, string) (bool, error) {
	return false, s.err
}
func (s brokenStore) Delete(context.Context, string) error { return s.err }

func newAuth(t *testing.T, options Options) *Auth {
	t.Helper()
	t.Setenv("AUTH_ISSUER_URL", settings.IssuerURL)
	t.Setenv("AUTH_APP_ID", settings.AppID)
	t.Setenv("AUTH_CLIENT_SECRET", settings.ClientSecret)
	t.Setenv("AUTH_APP_URL", settings.AppURL)
	auth, err := New(options)
	if err != nil {
		t.Fatal(err)
	}
	return auth
}

func TestAnAppThatAsksEverybodyToSignIn(t *testing.T) {
	auth := newAuth(t, Options{SessionStore: brokenStore{}, KeyStore: FileKeyStore(t.TempDir() + "/key.json")})
	mux := http.NewServeMux()
	auth.AddRoutes(mux)
	app := auth.RequireSignIn(mux)

	for path, want := range map[string]int{
		"/auth/sign-in":         http.StatusSeeOther,
		"/auth-setup/jwks.json": http.StatusOK,
		"/orders":               http.StatusUnauthorized,
	} {
		if got := ask(app, path).StatusCode; got != want {
			t.Errorf("%s = %d, want %d", path, got, want)
		}
	}
}

func TestComesBackToAPageUnderAPrefix(t *testing.T) {
	auth := newAuth(t, Options{SessionStore: brokenStore{}})
	orders := http.StripPrefix("/orders", auth.RequireSignIn(http.NotFoundHandler()))

	res := ask(orders, "/orders/today?page=2", "Accept", "text/html")

	want := "https://orders.example.com/auth/sign-in?" + url.Values{"return_to": {"/orders/today?page=2"}}.Encode()
	if got := res.Header.Get("Location"); got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
}

func TestDoesNotTellTheBrowserWhatIsWrongWithTheStore(t *testing.T) {
	auth := newAuth(t, Options{SessionStore: brokenStore{errors.New("the store is down")}})
	page := auth.AuthorizePerson()(func(Person, http.ResponseWriter, *http.Request) { t.Error("let in") })
	res := ask(page, "/orders", "Cookie", "__Host-teppen_auth_app-3Fq9LmT2=x")

	body := new(strings.Builder)
	_ = res.Write(body)
	if res.StatusCode != http.StatusInternalServerError || strings.Contains(body.String(), "the store") {
		t.Errorf("answer = %s", body)
	}
}

func TestDoesNotStartWithAnAPIThatNeedsSettingsTheAppHasNot(t *testing.T) {
	auth := newAuth(t, Options{})
	t.Setenv("AUTH_API_IDENTIFIER", "")
	for want, register := range map[string]func(){
		"SessionStore":        func() { auth.AuthorizePerson() },
		"AUTH_API_IDENTIFIER": func() { auth.AuthorizeSystemUser("orders:read") },
		"スコープ":                func() { auth.AuthorizePerson("") },
	} {
		func() {
			defer func() {
				if why, _ := recover().(string); !strings.Contains(why, want) {
					t.Errorf("says %q, not %s", why, want)
				}
			}()
			register()
		}()
	}
}

func TestAnAPIOnlyForAppsNeedsNoSignIn(t *testing.T) {
	auth := newAuth(t, Options{})
	t.Setenv("AUTH_API_IDENTIFIER", "orders")
	api := auth.AuthorizePerson("orders:read")(func(Person, http.ResponseWriter, *http.Request) { t.Error("let in") })

	res := ask(api, "/api/orders", "Accept", "text/html")

	if got := res.Header.Get("WWW-Authenticate"); res.StatusCode != http.StatusUnauthorized || got != "Bearer" {
		t.Errorf("answer = %d %q", res.StatusCode, got)
	}
}

func TestTellsWhatIsMissingToCallAsASystemUserOnlyWhenItIsUsed(t *testing.T) {
	t.Setenv("AUTH_SYSTEM_USER_ID", "")
	for want, options := range map[string]Options{
		"KeyStore":            {},
		"AUTH_SYSTEM_USER_ID": {KeyStore: FileKeyStore(t.TempDir() + "/key.json")},
	} {
		client := newAuth(t, options).ClientAsSystemUser("https://auth.example.com/apis/api-stock001")
		res, err := client.Get("https://stock.example.com")
		if err == nil {
			_ = res.Body.Close()
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, not about %s", err, want)
		}
	}
}
