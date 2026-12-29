package teppenauth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/go-jose/go-jose/v4/jwt"
)

// Caller is who calls the app's API: another app, for a person or as one of its system users.
type Caller struct {
	ClientID     string   `json:"client_id"`
	UserID       *int64   `json:"user_id"`        // nil for a system user
	SystemUserID *string  `json:"system_user_id"` // nil for a person
	Scopes       []string `json:"scopes"`
	JTI          string   `json:"jti"`
}

// API is what this app serves to other apps, which call it with tokens of the auth app.
type API struct {
	settings APISettings
	keys     *issuerKeys
}

func NewAPI(settings APISettings) *API {
	return &API{settings: settings, keys: newIssuerKeys(settings.IssuerURL)}
}

type callerKey struct{}

// RequireScopes lets in the apps whose token has all of the scopes, and nobody else.
func (a *API) RequireScopes(scope string, more ...string) func(http.Handler) http.Handler {
	scopes := append([]string{scope}, more...)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			caller, err := a.caller(r, scopes)
			if err != nil {
				refuse(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, caller)))
		})
	}
}

// CallerFrom returns who makes a request that RequireScopes let in. It panics for any other request.
func CallerFrom(ctx context.Context) Caller {
	caller, ok := ctx.Value(callerKey{}).(Caller)
	if !ok {
		panic("CallerFrom は、RequireScopes を付けた API の中で使ってください")
	}
	return caller
}

var bearer = regexp.MustCompile(`^(?i:Bearer) +(\S+)$`)

func (a *API) caller(r *http.Request, scopes []string) (Caller, error) {
	token := bearer.FindStringSubmatch(r.Header.Get("Authorization"))
	if token == nil {
		return Caller{}, &Refusal{http.StatusUnauthorized, "トークンがありません。", "Bearer"}
	}
	caller, err := a.read(token[1])
	switch {
	case errors.Is(err, errNoKeys):
		slog.Error("teppen-auth: a token cannot be checked", "error", err)
		return Caller{}, &Refusal{http.StatusServiceUnavailable, "認証アプリから鍵を取れないため、トークンを確かめられません。", ""}
	case errors.Is(err, jwt.ErrExpired):
		return Caller{}, &Refusal{http.StatusUnauthorized, "トークンの期限が切れています。", `Bearer error="invalid_token"`}
	case err != nil:
		return Caller{}, &Refusal{http.StatusUnauthorized, "トークンが正しくありません。", `Bearer error="invalid_token"`}
	}
	for _, scope := range scopes {
		if !slices.Contains(caller.Scopes, scope) {
			challenge := fmt.Sprintf(`Bearer error="insufficient_scope", scope="%s"`, strings.Join(scopes, " "))
			return Caller{}, &Refusal{http.StatusForbidden, "トークンのスコープが足りません。", challenge}
		}
	}
	return caller, nil
}

var userID = regexp.MustCompile(`^[1-9][0-9]*$`)

// read checks the token as the auth app's ADR-020 §3 says.
func (a *API) read(token string) (Caller, error) {
	var claims struct {
		Subject  string `json:"sub"`
		ClientID string `json:"client_id"`
		JTI      string `json:"jti"`
		Scope    string `json:"scope"`
	}
	// The auth app signs ID tokens with the same keys.
	isAccessToken := func(typ string) bool {
		return strings.EqualFold(typ, "at+jwt") || strings.EqualFold(typ, "application/at+jwt")
	}
	if err := a.keys.read(token, a.settings.IssuerURL, a.settings.Identifier, isAccessToken, &claims); err != nil {
		return Caller{}, err
	}
	if claims.ClientID == "" || claims.JTI == "" {
		return Caller{}, errors.New("no client_id or jti")
	}
	caller := Caller{ClientID: claims.ClientID, Scopes: strings.Fields(claims.Scope), JTI: claims.JTI}
	switch {
	case userID.MatchString(claims.Subject):
		id, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			return Caller{}, err
		}
		caller.UserID = &id
	case strings.HasPrefix(claims.Subject, "sysuser-"):
		caller.SystemUserID = &claims.Subject
	default:
		return Caller{}, errors.New("sub is neither a user nor a system user")
	}
	return caller, nil
}
