package ginauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	"github.com/gin-gonic/gin"
)

// What the contract (clients/contract) leaves to each framework: how an app puts the parts together.

type emptyStore struct{}

func (emptyStore) Read(context.Context, string) (string, bool, error)            { return "", false, nil }
func (emptyStore) Add(context.Context, string, string, time.Time) error          { return nil }
func (emptyStore) Replace(context.Context, string, string, string) (bool, error) { return false, nil }
func (emptyStore) Delete(context.Context, string) error                          { return nil }

func ask(engine *gin.Engine, path string) *http.Response {
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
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
	after := func(*gin.Context) { ran = true }

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	batch := func(teppenauth.SystemUser, *gin.Context) { ran = true }
	engine.GET("/api/orders", AuthorizeSystemUser(auth, "orders:read")(batch), after)
	engine.Use(RequireSignIn(auth))
	AddRoutes(engine, auth)
	engine.GET("/orders", after)

	if got := ask(engine, "/auth/sign-in").StatusCode; got != http.StatusSeeOther {
		t.Errorf("signing in = %d", got)
	}
	if got := ask(engine, "/orders").StatusCode; got != http.StatusUnauthorized {
		t.Errorf("a page = %d", got)
	}
	if got := ask(engine, "/api/orders").Header.Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("the API asks for %q", got)
	}
	if ran {
		t.Error("a handler ran for a request that was refused")
	}
}
