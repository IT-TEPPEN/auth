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
	signIn, err := teppenauth.NewSignIn(teppenauth.Settings{
		IssuerURL: "https://auth.example.com", AppID: "app-3Fq9LmT2", ClientSecret: "secret",
		AppURL: "https://orders.example.com",
	}, emptyStore{})
	if err != nil {
		t.Fatal(err)
	}
	api := teppenauth.NewAPI(teppenauth.APISettings{IssuerURL: "https://auth.example.com", Identifier: "orders"})
	ran := false
	show := func(*gin.Context) { ran = true }

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/api/orders", Middleware(api.RequireScopes("orders:read")), show)
	engine.Use(Middleware(signIn.Require))
	AddRoutes(engine, signIn)
	engine.GET("/orders", show)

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

func TestGoesOnWithWhatTheMiddlewareAdds(t *testing.T) {
	type key struct{}
	add := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, "added")))
		})
	}
	engine := gin.New()
	engine.GET("/", Middleware(add), func(c *gin.Context) {
		c.String(http.StatusTeapot, "%v", c.Request.Context().Value(key{}))
	})

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusTeapot || w.Body.String() != "added" {
		t.Errorf("answer = %d %s", w.Code, w.Body)
	}
}
