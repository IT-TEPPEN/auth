package oidcserver

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

const (
	// CallbackPath is where the sign-in screen sends the browser back, with the request's ID.
	CallbackPath = AuthorizationPath + "/callback"
	// signInScreen is the screen's path. It sends the browser to CallbackPath?id=... once the
	// password is accepted.
	signInScreen = "/sign-in"
	// requestParam carries the authorization request's ID to the screen and back.
	requestParam = "authorization_request"
)

// RegisterAuthorize serves /oauth2/authorize and its callback. oauth2 is the /oauth2 group.
func (s *Server) RegisterAuthorize(oauth2 *gin.RouterGroup) {
	oauth2.GET(strings.TrimPrefix(AuthorizationPath, "/oauth2"), noStore, s.routes)
	oauth2.GET(strings.TrimPrefix(CallbackPath, "/oauth2"), noStore, s.resume)
}

// noStore: the answers carry codes, or depend on the browser's sign-in.
func noStore(c *gin.Context) { c.Header("Cache-Control", "no-store") }

// VerifyAuthRequest finds the app, against which the library checks the redirect_uri before
// anything is sent to it.
func (s *Server) VerifyAuthRequest(ctx context.Context, r *op.Request[oidc.AuthRequest]) (*op.ClientRequest[oidc.AuthRequest], error) {
	if r.Data.RequestParam != "" {
		return nil, oidc.ErrRequestNotSupported()
	}
	output, err := s.usecases.FindClientUsecase.Run(ctx, app.FindClientInput{ClientID: r.Data.ClientID})
	if errors.Is(err, app.ErrUnknownClient) {
		return nil, oidc.ErrInvalidRequest().WithParent(err).WithDescription("client_id のアプリは SSO を使えません。")
	}
	if err != nil {
		return nil, serverError(ctx, err)
	}
	return &op.ClientRequest[oidc.AuthRequest]{
		Request: r, Client: client{id: r.Data.ClientID, sso: output.Client, allowHTTP: s.allowHTTP},
	}, nil
}

// Authorize is called once the library has checked the request. Errors go to the redirect_uri unless
// they are status errors.
func (s *Server) Authorize(ctx context.Context, r *op.ClientRequest[oidc.AuthRequest]) (*op.Redirect, error) {
	data := r.Data
	output, err := s.usecases.StartAuthorizationUsecase.Run(ctx, app.StartAuthorizationInput{
		ClientID: data.ClientID, RedirectURI: data.RedirectURI, Scopes: data.Scopes, State: data.State, Nonce: data.Nonce,
		CodeChallenge: data.CodeChallenge, CodeChallengeMethod: string(data.CodeChallengeMethod),
		Prompt: data.Prompt, MaxAge: data.MaxAge, SignInKey: s.signInKey(r.Header),
	})
	if err != nil {
		return nil, authorizeError(ctx, err)
	}
	return op.NewRedirect(next(output)), nil
}

func authorizeError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, app.ErrUnknownClient), errors.Is(err, app.ErrRedirectURINotRegistered):
		return op.AsStatusError(oidc.ErrInvalidRequest().WithParent(err).WithDescription("%s", err.Error()), http.StatusBadRequest)
	case errors.Is(err, app.ErrConsentRequired):
		return oidc.ErrAccessDenied().WithParent(err).WithDescription("管理者が承認していないアプリには、まだサインインできません。")
	case errors.Is(err, app.ErrLoginRequired):
		return oidc.ErrLoginRequired().WithParent(err)
	case errors.Is(err, domain.ErrOpenIDScopeRequired):
		return oidc.ErrInvalidScope().WithParent(err).WithDescription("scope に openid を含めてください。")
	case errors.Is(err, domain.ErrPKCERequired):
		return oidc.ErrInvalidRequest().WithParent(err).WithDescription("PKCE（code_challenge_method=S256 と code_challenge）を付けてください。")
	case errors.Is(err, app.ErrInvalidPrompt), errors.Is(err, domain.ErrInvalidState),
		errors.Is(err, domain.ErrInvalidNonce), errors.Is(err, domain.ErrInvalidRedirectURI):
		return oidc.ErrInvalidRequest().WithParent(err).WithDescription("%s", err.Error())
	}
	return serverError(ctx, err)
}

// resume is the callback from the sign-in screen.
func (s *Server) resume(c *gin.Context) {
	output, err := s.usecases.ResumeAuthorizationUsecase.Run(c, app.ResumeAuthorizationInput{
		RequestID: c.Query("id"), SignInKey: s.signInKey(c.Request.Header),
	})
	switch {
	case errors.Is(err, app.ErrAuthorizationRequestNotFound):
		c.String(http.StatusBadRequest, "サインインの要求の期限が切れたか、もう使われました。アプリからやり直してください。")
	case errors.Is(err, app.ErrConsentRequired):
		c.String(http.StatusForbidden, "管理者が承認していないアプリには、まだサインインできません。")
	case err != nil:
		_ = serverError(c, err)
		c.String(http.StatusInternalServerError, "サインインを続けられません。しばらくしてから、アプリからやり直してください。")
	default:
		c.Redirect(http.StatusFound, next(output))
	}
}

// next is the URL the browser goes to.
func next(a app.Authorization) string {
	if a.SignInFor != "" {
		return signInScreen + "?" + url.Values{requestParam: {a.SignInFor}}.Encode()
	}
	// The redirect_uri was compared exactly with a registered one, so it parses.
	u, _ := url.Parse(a.RedirectURI)
	q := u.Query()
	q.Set("code", a.Code)
	if a.State != "" {
		q.Set("state", a.State)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *Server) signInKey(h http.Header) string {
	c, err := (&http.Request{Header: h}).Cookie(s.signInCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

// client is an app as the library sees it, to check the redirect_uri, response_type and
// code_challenge_method. The scopes are decided by the use case, so the library keeps them all.
type client struct {
	id        string
	sso       *app.SSOClient
	allowHTTP bool
}

func (c client) GetID() string                       { return c.id }
func (c client) RedirectURIs() []string              { return c.sso.RedirectURIs }
func (c client) PostLogoutRedirectURIs() []string    { return nil }
func (c client) ApplicationType() op.ApplicationType { return op.ApplicationTypeWeb }
func (c client) AuthMethod() oidc.AuthMethod {
	if c.sso.Confidential {
		return oidc.AuthMethodBasic
	}
	return oidc.AuthMethodNone
}
func (c client) ResponseTypes() []oidc.ResponseType {
	return []oidc.ResponseType{oidc.ResponseTypeCode}
}
func (c client) GrantTypes() []oidc.GrantType {
	return []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken}
}
func (c client) LoginURL(string) string              { return signInScreen }
func (c client) AccessTokenType() op.AccessTokenType { return op.AccessTokenTypeJWT }
func (c client) IDTokenLifetime() time.Duration      { return 0 }

// DevMode lets public apps' redirect URIs be http where the settings allow http (ADR-025 §2).
func (c client) DevMode() bool                                                { return c.allowHTTP }
func (c client) RestrictAdditionalIdTokenScopes() func([]string) []string     { return nil }
func (c client) RestrictAdditionalAccessTokenScopes() func([]string) []string { return nil }
func (c client) IsScopeAllowed(string) bool                                   { return true }
func (c client) IDTokenUserinfoClaimsAssertion() bool                         { return false }
func (c client) ClockSkew() time.Duration                                     { return 0 }
