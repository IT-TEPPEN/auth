package teppenauth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// OtherAPI is an API of another app that this app calls as the person who is signed in (the auth app's
// ADR-010 §2.1), and the scopes it needs there.
type OtherAPI struct {
	Identifier string
	Scopes     []string
}

// signInRequest is what the app remembers while the person is at the auth app.
type signInRequest struct {
	State, Nonce, CodeVerifier string
	AskedFor                   string // authApp.asksFor
	ReturnTo                   string
}

type tokens struct{ access, refresh, id string }

// authAppError: the auth app gave no answer the app can use.
type authAppError struct {
	refusedWith string // the error code (RFC 6749 §5.2), if it gave one
	cause       error
}

func (e *authAppError) Error() string {
	if e.refusedWith != "" {
		return "the auth app refused: " + e.refusedWith
	}
	return "the auth app gave no answer to use: " + e.cause.Error()
}

func (e *authAppError) Unwrap() error { return e.cause }

func refusedWith(err error, code string) bool {
	var refused *authAppError
	return errors.As(err, &refused) && refused.refusedWith == code
}

// authApp is the auth app's single sign-on, for this app as a client (the auth app's ADR-010 §2).
type authApp struct {
	settings  Settings
	client    *http.Client
	keys      *issuerKeys
	scope     string
	resources []string
}

func newAuthApp(settings Settings, otherAPIs []OtherAPI) *authApp {
	// The auth app leaves out the scopes the app has no permission for.
	scopes := []string{"openid", "profile", "email", "own-organization:read"}
	var resources []string
	if len(otherAPIs) > 0 {
		// The auth app offers every scope at every resource, its own API included (RFC 8707 §2).
		resources = append(resources, settings.IssuerURL+"/api")
	}
	for _, api := range otherAPIs {
		for _, scope := range api.Scopes {
			if !slices.Contains(scopes, scope) {
				scopes = append(scopes, scope)
			}
		}
		if !slices.Contains(resources, api.Identifier) {
			resources = append(resources, api.Identifier)
		}
	}
	return &authApp{
		settings:  settings,
		client:    newHTTPClient(10 * time.Second),
		keys:      newIssuerKeys(settings.IssuerURL),
		scope:     strings.Join(scopes, " "),
		resources: resources,
	}
}

// asksFor is what a sign-in asks the person for: scopes and APIs, separated by spaces.
func (a *authApp) asksFor() string {
	return strings.Join(append([]string{a.scope}, a.resources...), " ")
}

func (a *authApp) redirectURI() string { return a.settings.AppURL + "/auth/callback" }

func (a *authApp) authorizationURL(asked signInRequest) string {
	challenge := sha256.Sum256([]byte(asked.CodeVerifier))
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {a.settings.AppID},
		"redirect_uri":          {a.redirectURI()},
		"scope":                 {a.scope},
		"state":                 {asked.State},
		"nonce":                 {asked.Nonce},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
		"resource":              a.resources,
	}
	return a.settings.IssuerURL + "/oauth2/authorize?" + query.Encode()
}

// signOutURL: returnTo is one of the post_logout_redirect_uris the owner registered.
func (a *authApp) signOutURL(idToken, returnTo string) string {
	query := url.Values{"id_token_hint": {idToken}, "post_logout_redirect_uri": {returnTo}}
	return a.settings.IssuerURL + "/oauth2/logout?" + query.Encode()
}

// exchange trades the code the person came back with, and tells who that is.
func (a *authApp) exchange(ctx context.Context, asked signInRequest, code string) (userID int64, t tokens, err error) {
	answer, err := a.token(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {a.redirectURI()},
		"code_verifier": {asked.CodeVerifier},
	})
	if err != nil {
		return 0, tokens{}, err
	}
	if t, err = answer.tokens(); err != nil {
		return 0, tokens{}, err
	}
	if userID, err = a.readIDToken(t.id, asked.Nonce); err != nil {
		return 0, tokens{}, &authAppError{cause: fmt.Errorf("ID token: %w", err)}
	}
	return userID, t, nil
}

func (a *authApp) readIDToken(idToken, nonce string) (int64, error) {
	var claims struct {
		Subject string `json:"sub"`
		Nonce   string `json:"nonce"`
	}
	// The auth app signs access tokens with the same keys.
	isIDToken := func(typ string) bool { return typ == "" || strings.EqualFold(typ, "JWT") }
	if err := a.keys.read(idToken, a.settings.IssuerURL, a.settings.AppID, isIDToken, &claims); err != nil {
		return 0, err
	}
	if claims.Nonce != nonce {
		return 0, errors.New("another nonce")
	}
	return strconv.ParseInt(claims.Subject, 10, 64)
}

// refresh: the auth app refuses with invalid_grant once the sign-in is over.
func (a *authApp) refresh(ctx context.Context, refreshToken string) (tokens, error) {
	answer, err := a.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
	if err != nil {
		return tokens{}, err
	}
	// Without checking the ID token: a failure would lose the new refresh token, and use the old one again.
	return answer.tokens()
}

// trade returns the token for the API, and how long it lasts (RFC 8693).
func (a *authApp) trade(ctx context.Context, accessToken, apiIdentifier string) (string, time.Duration, error) {
	answer, err := a.token(ctx, url.Values{
		"grant_type":         {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token":      {accessToken},
		"subject_token_type": {"urn:ietf:params:oauth:token-type:access_token"},
		"resource":           {apiIdentifier},
	})
	if err != nil {
		return "", 0, err
	}
	if answer.AccessToken == "" || answer.ExpiresIn == 0 {
		return "", 0, &authAppError{cause: errors.New("no token, or without expires_in")}
	}
	return answer.AccessToken, time.Duration(answer.ExpiresIn) * time.Second, nil
}

func (a *authApp) userInfo(ctx context.Context, accessToken string, userID int64) (User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.settings.IssuerURL+"/oauth2/userinfo", nil)
	if err != nil {
		return User{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	var claims struct {
		Subject       string             `json:"sub"`
		Email         *string            `json:"email"`
		Name          *string            `json:"name"`
		FamilyName    *string            `json:"family_name"`
		GivenName     *string            `json:"given_name"`
		EmployeeNum   *string            `json:"employee_num"`
		PHSNumber     *string            `json:"phs_number"`
		Organizations []UserOrganization `json:"organizations"`
	}
	if err := a.ask(req, &claims); err != nil {
		return User{}, err
	}
	// OIDC Core §5.3.2: the answer may not be about another person.
	if claims.Subject != strconv.FormatInt(userID, 10) {
		return User{}, &authAppError{cause: errors.New("userinfo of another person")}
	}
	return User{
		ID: userID, Email: claims.Email, Name: claims.Name, LastName: claims.FamilyName, FirstName: claims.GivenName,
		EmployeeNum: claims.EmployeeNum, PHSNumber: claims.PHSNumber, Organizations: claims.Organizations,
	}, nil
}

type tokenAnswer struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (t tokenAnswer) tokens() (tokens, error) {
	if t.AccessToken == "" || t.RefreshToken == "" || t.IDToken == "" {
		return tokens{}, &authAppError{cause: errors.New("a token is missing")}
	}
	return tokens{access: t.AccessToken, refresh: t.RefreshToken, id: t.IDToken}, nil
}

func (a *authApp) token(ctx context.Context, form url.Values) (tokenAnswer, error) {
	body := strings.NewReader(form.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.settings.IssuerURL+"/oauth2/token", body)
	if err != nil {
		return tokenAnswer{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(a.settings.AppID), url.QueryEscape(a.settings.ClientSecret)) // RFC 6749 §2.3.1
	var answer tokenAnswer
	err = a.ask(req, &answer)
	return answer, err
}

// ask writes the answer to answer. No error quotes it: it can hold tokens.
func (a *authApp) ask(req *http.Request, answer any) error {
	res, err := a.client.Do(req)
	if err != nil {
		return &authAppError{cause: err}
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return &authAppError{cause: err}
	}
	if res.StatusCode != http.StatusOK {
		var refused struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &refused) // the status tells enough
		return &authAppError{refusedWith: refused.Error, cause: fmt.Errorf("status %d", res.StatusCode)}
	}
	if json.Unmarshal(body, answer) != nil {
		return &authAppError{cause: errors.New("not the JSON it should be")}
	}
	return nil
}
