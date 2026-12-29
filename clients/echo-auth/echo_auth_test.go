package echoauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	"github.com/labstack/echo/v5"
)

// What the contract (clients/contract) leaves to each framework: how an app puts the parts together.

type emptyStore struct{}

func (emptyStore) Read(context.Context, string) (string, bool, error)            { return "", false, nil }
func (emptyStore) Add(context.Context, string, string, time.Time) error          { return nil }
func (emptyStore) Replace(context.Context, string, string, string) (bool, error) { return false, nil }
func (emptyStore) Delete(context.Context, string) error                          { return nil }

func ask(e *echo.Echo, path string) *http.Response {
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w.Result()
}

func TestAnAppThatAsksEverybodyToSignIn(t *testing.T) {
	t.Setenv("AUTH_ISSUER_URL", "https://auth.example.com")
	t.Setenv("AUTH_APP_ID", "app-3Fq9LmT2")
	t.Setenv("AUTH_CLIENT_SECRET", "secret")
	t.Setenv("AUTH_APP_URL", "https://orders.example.com")
	t.Setenv("AUTH_API_IDENTIFIER", "orders")
	auth, err := teppenauth.New(teppenauth.Options{SessionStore: emptyStore{}})
	if err != nil {
		t.Fatal(err)
	}
	ran := false
	show := func(*echo.Context) error { ran = true; return nil }

	e := echo.New()
	batch := func(teppenauth.SystemUser, *echo.Context) error { ran = true; return nil }
	e.GET("/api/orders", AuthorizeSystemUser(auth, "orders:read")(batch))
	AddRoutes(e, auth)
	e.Group("", RequireSignIn(auth)).GET("/orders", show)

	if got := ask(e, "/auth/sign-in").StatusCode; got != http.StatusSeeOther {
		t.Errorf("signing in = %d", got)
	}
	if got := ask(e, "/orders").StatusCode; got != http.StatusUnauthorized {
		t.Errorf("a page = %d", got)
	}
	if got := ask(e, "/api/orders").Header.Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("the API asks for %q", got)
	}
	if ran {
		t.Error("a handler ran for a request that was refused")
	}
}

func TestTheErrorOfAHandlerIsEchos(t *testing.T) {
	handle := inEcho(func(handler teppenauth.HandlerFor[teppenauth.Person]) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler(teppenauth.Person{}, w, r) })
	})
	e := echo.New()
	e.GET("/", handle(func(teppenauth.Person, *echo.Context) error { return echo.NewHTTPError(http.StatusTeapot, "") }))

	if got := ask(e, "/").StatusCode; got != http.StatusTeapot {
		t.Errorf("answer = %d", got)
	}
}
