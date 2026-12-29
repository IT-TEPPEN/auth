package oidcserver

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

const (
	// CallbackPath is where the sign-in and the consent screens send the browser back, with the
	// request's ID.
	CallbackPath = AuthorizationPath + "/callback"
	// signInScreen and consentScreen are the screens' paths. They send the browser to
	// CallbackPath?id=... once the password is accepted, or the person allowed or refused the app.
	signInScreen  = "/sign-in"
	consentScreen = "/consent"
	// stoppedAppScreen tells the person that an administrator stopped the app (ADR-026 §4).
	stoppedAppScreen = "/stopped-app"
	// requestParam carries the authorization request's ID to the screen and back.
	requestParam = "authorization_request"
)

// RegisterAuthorize serves /oauth2/authorize and its callback. oauth2 is the /oauth2 group.
func (s *Server) RegisterAuthorize(oauth2 *gin.RouterGroup) {
	oauth2.GET(strings.TrimPrefix(AuthorizationPath, "/oauth2"), noStore, s.routes)
	oauth2.POST(strings.TrimPrefix(AuthorizationPath, "/oauth2"), noStore, authorizeByGet)
	oauth2.GET(strings.TrimPrefix(CallbackPath, "/oauth2"), noStore, s.resume)
}

// authorizeByGet sends a request made with POST (OIDC Core §3.1.2.1) on as GET. The browser sends the
// sign-in cookie, which is SameSite=Lax, with another site's GET but not with its POST.
func authorizeByGet(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, httpx.MaxBodyBytes)
	if err := c.Request.ParseForm(); err != nil {
		op.WriteError(c.Writer, c.Request, oidc.ErrInvalidRequest().WithParent(err).WithDescription("The form cannot be read."), nil)
		return
	}
	c.Redirect(http.StatusSeeOther, AuthorizationPath+"?"+c.Request.PostForm.Encode())
}

// noStore: the answers carry codes, or depend on the browser's sign-in.
func noStore(c *gin.Context) { c.Header("Cache-Control", "no-store") }

// VerifyAuthRequest finds the app, against which the library checks the redirect_uri before
// anything is sent to it.
func (s *Server) VerifyAuthRequest(ctx context.Context, r *op.Request[oidc.AuthRequest]) (*op.ClientRequest[oidc.AuthRequest], error) {
	output, err := s.usecases.FindClientUsecase.Run(ctx, app.FindClientInput{ClientID: r.Data.ClientID})
	if errors.Is(err, app.ErrUnknownClient) {
		return nil, oidc.ErrInvalidRequest().WithParent(err).WithDescription("No app signs people in with this client_id.")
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
	// Here, not in VerifyAuthRequest, so that the app is told (OIDC Core §3.1.2.6).
	if data.RequestParam != "" {
		return nil, oidc.ErrRequestNotSupported()
	}
	output, err := s.usecases.StartAuthorizationUsecase.Run(ctx, app.StartAuthorizationInput{
		ClientID: data.ClientID, RedirectURI: data.RedirectURI, Scopes: data.Scopes, State: data.State, Nonce: data.Nonce,
		CodeChallenge: data.CodeChallenge, CodeChallengeMethod: string(data.CodeChallengeMethod),
		Resources: resources(r.Form),
		Prompt:    data.Prompt, MaxAge: data.MaxAge, SignInKey: s.signInKey(r.Header),
	})
	// The person learns why here, not from an app that was stopped. prompt=none shows them nothing.
	if errors.Is(err, app.ErrClientStopped) && !slices.Contains(data.Prompt, oidc.PromptNone) {
		return op.NewRedirect(stoppedAppScreen), nil
	}
	if err != nil {
		return nil, authorizeError(ctx, err)
	}
	return op.NewRedirect(next(output)), nil
}

// resources: the library reads no resource (RFC 8707). A parameter without a value counts as left out
// (RFC 6749 §3.1).
func resources(form url.Values) []string {
	return slices.DeleteFunc(slices.Clone(form["resource"]), func(v string) bool { return v == "" })
}

// authorizeError: descriptions are ASCII (RFC 6749 §4.1.2.1), as on the token endpoint.
func authorizeError(ctx context.Context, err error) error {
	invalid := func(description string) error {
		return oidc.ErrInvalidRequest().WithParent(err).WithDescription("%s", description)
	}
	switch {
	case errors.Is(err, app.ErrUnknownClient):
		return op.AsStatusError(invalid("No app signs people in with this client_id."), http.StatusBadRequest)
	case errors.Is(err, app.ErrRedirectURINotRegistered):
		return op.AsStatusError(invalid("redirect_uri is not registered for the app."), http.StatusBadRequest)
	case errors.Is(err, app.ErrClientStopped):
		return oidc.ErrUnauthorizedClient().WithParent(err).WithDescription("An administrator stopped the app.")
	case errors.Is(err, app.ErrConsentRequired):
		// OIDC Core §3.1.2.6; the library has no constructor for it.
		return (&oidc.Error{ErrorType: "consent_required"}).WithParent(err).
			WithDescription("The person has not allowed the app what it asks for.")
	case errors.Is(err, app.ErrLoginRequired):
		return oidc.ErrLoginRequired().WithParent(err)
	case errors.Is(err, domain.ErrOpenIDScopeRequired):
		return oidc.ErrInvalidScope().WithParent(err).WithDescription("scope must include openid.")
	case errors.Is(err, app.ErrUnknownResource):
		return oidc.ErrInvalidTarget().WithParent(err).WithDescription("Each resource must be the identifier of an API.")
	case errors.Is(err, app.ErrTooManyResources):
		return oidc.ErrInvalidTarget().WithParent(err).WithDescription("Too many resources.")
	case errors.Is(err, domain.ErrPKCERequired):
		return invalid("PKCE is required: send code_challenge with code_challenge_method=S256.")
	case errors.Is(err, app.ErrInvalidPrompt):
		return invalid("prompt=none must be used alone.")
	case errors.Is(err, domain.ErrInvalidState):
		return invalid("state is too long.")
	case errors.Is(err, domain.ErrInvalidNonce):
		return invalid("nonce is too long.")
	case errors.Is(err, domain.ErrInvalidRedirectURI):
		return invalid("redirect_uri must be an absolute URI without a fragment.")
	}
	return serverError(ctx, err)
}

// resume is the callback from the sign-in and the consent screens.
func (s *Server) resume(c *gin.Context) {
	output, err := s.usecases.ResumeAuthorizationUsecase.Run(c, app.ResumeAuthorizationInput{
		RequestID: c.Query("id"), SignInKey: s.signInKey(c.Request.Header),
	})
	switch {
	case errors.Is(err, app.ErrAuthorizationRequestNotFound):
		c.String(http.StatusBadRequest, "サインインの要求の期限が切れたか、もう使われました。アプリからやり直してください。")
	case errors.Is(err, app.ErrClientStopped):
		c.Redirect(http.StatusFound, stoppedAppScreen)
	case err != nil:
		_ = serverError(c, err)
		c.String(http.StatusInternalServerError, "サインインを続けられません。しばらくしてから、アプリからやり直してください。")
	default:
		c.Redirect(http.StatusFound, next(output))
	}
}

// next is the URL the browser goes to.
func next(a app.Authorization) string {
	switch {
	case a.SignInFor != "":
		return signInScreen + "?" + url.Values{requestParam: {a.SignInFor}}.Encode()
	case a.ConsentFor != "":
		return consentScreen + "?" + url.Values{requestParam: {a.ConsentFor}}.Encode()
	}
	// The redirect_uri was compared exactly with a registered one, so it parses.
	u, _ := url.Parse(a.RedirectURI)
	q := u.Query()
	if a.Refused {
		q.Set("error", string(oidc.AccessDenied))
		q.Set("error_description", "The person refused the app.")
	} else {
		q.Set("code", a.Code)
	}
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
	return []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken, oidc.GrantTypeTokenExchange}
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
