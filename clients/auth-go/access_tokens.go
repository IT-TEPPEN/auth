package teppenauth

import (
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

// caller is who calls the app's API: another app, for a person or as one of its system users.
type caller struct {
	clientID     string
	userID       int64  // 0 for a system user
	systemUserID string // "" for a person
	scopes       []string
	jti          string
}

// accessTokens are those of the auth app that other apps call the API of this app with.
type accessTokens struct {
	issuerURL, apiIdentifier string
	keys                     *issuerKeys
}

func accessTokensFromEnvironment() (*accessTokens, error) {
	env, err := readEnvironment("ほかのアプリへの API の提供", "AUTH_ISSUER_URL", "AUTH_API_IDENTIFIER")
	if err != nil {
		return nil, err
	}
	return &accessTokens{issuerURL: env[0], apiIdentifier: env[1], keys: newIssuerKeys(env[0])}, nil
}

var bearer = regexp.MustCompile(`^(?i:Bearer)(?: +(.*))?$`)

// bearerToken: the token is "" if the request has none where one should be.
func bearerToken(r *http.Request) (token string, found bool) {
	header := bearer.FindStringSubmatch(r.Header.Get("Authorization"))
	if header == nil {
		return "", false
	}
	return header[1], true
}

// caller returns a Refusal unless token has all of the scopes.
func (a *accessTokens) caller(token string, scopes []string) (caller, error) {
	if token == "" {
		return caller{}, &Refusal{http.StatusUnauthorized, "トークンがありません。", "Bearer"}
	}
	from, err := a.read(token)
	switch {
	case errors.Is(err, errNoKeys):
		slog.Error("teppen-auth: a token cannot be checked", "error", err)
		return caller{}, &Refusal{http.StatusServiceUnavailable, "認証アプリから鍵を取れないため、トークンを確かめられません。", ""}
	case errors.Is(err, jwt.ErrExpired):
		return caller{}, &Refusal{http.StatusUnauthorized, "トークンの期限が切れています。", `Bearer error="invalid_token"`}
	case err != nil:
		return caller{}, &Refusal{http.StatusUnauthorized, "トークンが正しくありません。", `Bearer error="invalid_token"`}
	}
	for _, scope := range scopes {
		if !slices.Contains(from.scopes, scope) {
			challenge := fmt.Sprintf(`Bearer error="insufficient_scope", scope="%s"`, strings.Join(scopes, " "))
			return caller{}, &Refusal{http.StatusForbidden, "トークンのスコープが足りません。", challenge}
		}
	}
	return from, nil
}

var userID = regexp.MustCompile(`^[1-9][0-9]*$`)

// read checks the token as the auth app's ADR-020 §3 says.
func (a *accessTokens) read(token string) (caller, error) {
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
	if err := a.keys.read(token, a.issuerURL, a.apiIdentifier, isAccessToken, &claims); err != nil {
		return caller{}, err
	}
	if claims.ClientID == "" || claims.JTI == "" {
		return caller{}, errors.New("no client_id or jti")
	}
	from := caller{clientID: claims.ClientID, scopes: strings.Fields(claims.Scope), jti: claims.JTI}
	switch {
	case userID.MatchString(claims.Subject):
		id, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			return caller{}, err
		}
		from.userID = id
	case strings.HasPrefix(claims.Subject, "sysuser-"):
		from.systemUserID = claims.Subject
	default:
		return caller{}, errors.New("sub is neither a user nor a system user")
	}
	return from, nil
}
