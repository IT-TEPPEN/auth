package oidcserver

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
)

// oauth2 is the /oauth2 group.
func (s *Server) RegisterToken(oauth2 *gin.RouterGroup) {
	oauth2.POST(strings.TrimPrefix(TokenPath, "/oauth2"), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, httpx.MaxBodyBytes)
		if c.GetHeader("Authorization") != "" {
			c.Writer = challenging{c.Writer}
		}
		s.routes(c)
	})
}

// challenging adds the challenge to a 401 for an app that authenticated with the Authorization header
// (RFC 6749 §5.2).
type challenging struct{ gin.ResponseWriter }

func (w challenging) WriteHeader(status int) {
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", `Basic realm="oauth2"`)
	}
	w.ResponseWriter.WriteHeader(status)
}

// VerifyClient only reads the client's credentials: the use case checks them, with the rest of the
// request. Of the grants that begin with the client, the authorization code, the refresh token and
// the token exchange are served, and only with OIDC_ENABLED.
func (s *Server) VerifyClient(_ context.Context, r *op.Request[op.ClientCredentials]) (op.Client, error) {
	switch oidc.GrantType(r.Form.Get("grant_type")) {
	case oidc.GrantTypeCode:
		if s.usecases.ExchangeAuthorizationCodeUsecase == nil {
			return nil, oidc.ErrUnsupportedGrantType()
		}
	case oidc.GrantTypeRefreshToken:
		if s.usecases.RefreshUserTokensUsecase == nil {
			return nil, oidc.ErrUnsupportedGrantType()
		}
	case oidc.GrantTypeTokenExchange:
		if s.usecases.ExchangeAccessTokenUsecase == nil {
			return nil, oidc.ErrUnsupportedGrantType()
		}
	default:
		return nil, oidc.ErrUnsupportedGrantType()
	}
	if r.Data.ClientAssertion != "" || r.Data.ClientAssertionType != "" {
		return nil, unauthenticated(oidc.ErrInvalidClient().WithDescription("Authenticate with client_secret_basic or client_secret_post, or as a public client."))
	}
	return credentials{client: client{id: r.Data.ClientID, sso: &app.SSOClient{}}, secret: r.Data.ClientSecret}, nil
}

// credentials are what the app sent to authenticate. The library sees a client allowed every grant;
// the use case decides.
type credentials struct {
	client
	secret string
}

// CodeExchange trades the authorization code for the person's tokens (ADR-010 §2). Descriptions are
// ASCII (RFC 6749 §5.2).
func (s *Server) CodeExchange(ctx context.Context, r *op.ClientRequest[oidc.AccessTokenRequest]) (*op.Response, error) {
	if err := s.refuseOtherResources(r.Form); err != nil {
		return nil, err
	}
	var in app.ExchangeAuthorizationCodeInput
	for name, value := range map[string]*string{"code": &in.Code, "redirect_uri": &in.RedirectURI, "code_verifier": &in.CodeVerifier} {
		v, err := single(r.Form, name)
		if err != nil {
			return nil, err
		}
		*value = v
	}
	sent := r.Client.(credentials)
	in.ClientID, in.ClientSecret = sent.id, sent.secret
	output, err := s.usecases.ExchangeAuthorizationCodeUsecase.Run(ctx, in)
	switch {
	case errors.Is(err, app.ErrClientNotAuthenticated):
		return nil, unauthenticated(oidc.ErrInvalidClient().WithParent(err).
			WithDescription("Send the client_id of an app that signs people in, with an active client_secret if the app is confidential."))
	case errors.Is(err, app.ErrAuthorizationCodeReused):
		return nil, oidc.ErrInvalidGrant().WithParent(err).WithDescription("The code was used before.")
	case errors.Is(err, app.ErrAuthorizationCodeInvalid):
		return nil, oidc.ErrInvalidGrant().WithParent(err).
			WithDescription("The code is unknown or expired, was issued for another client_id or redirect_uri, or code_verifier does not match.")
	case err != nil:
		return nil, serverError(ctx, err)
	}
	token := output.Token
	return op.NewResponse(tokenResponse{
		AccessToken: output.AccessToken, TokenType: oidc.BearerToken,
		ExpiresIn: int64(token.ExpiresAt().Sub(token.IssuedAt()).Seconds()), Scope: token.Scopes().String(),
		IDToken: output.IDToken, RefreshToken: output.RefreshToken,
	}), nil
}

// RefreshToken trades the person's refresh token for new tokens and a new refresh token (ADR-027 §7).
func (s *Server) RefreshToken(ctx context.Context, r *op.ClientRequest[oidc.RefreshTokenRequest]) (*op.Response, error) {
	if err := s.refuseOtherResources(r.Form); err != nil {
		return nil, err
	}
	var in app.RefreshUserTokensInput
	for name, value := range map[string]*string{"refresh_token": &in.RefreshToken, "scope": &in.Scope} {
		v, err := single(r.Form, name)
		if err != nil {
			return nil, err
		}
		*value = v
	}
	sent := r.Client.(credentials)
	in.ClientID, in.ClientSecret = sent.id, sent.secret
	output, err := s.usecases.RefreshUserTokensUsecase.Run(ctx, in)
	switch {
	case errors.Is(err, app.ErrClientNotAuthenticated):
		return nil, unauthenticated(oidc.ErrInvalidClient().WithParent(err).
			WithDescription("Send the client_id of an app that signs people in, with an active client_secret if the app is confidential."))
	case errors.Is(err, app.ErrRefreshTokenReused):
		return nil, oidc.ErrInvalidGrant().WithParent(err).
			WithDescription("The refresh_token was replaced before. The refresh tokens of the sign-in are stopped; sign the person in again.")
	case errors.Is(err, app.ErrRefreshTokenInvalid):
		return nil, oidc.ErrInvalidGrant().WithParent(err).
			WithDescription("The refresh_token is unknown, stopped or issued to another client_id, or the sign-in has ended.")
	case errors.Is(err, app.ErrScopeNotGranted):
		return nil, oidc.ErrInvalidScope().WithParent(err).WithDescription("Ask only for scopes that the refresh_token was granted.")
	case err != nil:
		return nil, serverError(ctx, err)
	}
	token := output.Token
	return op.NewResponse(tokenResponse{
		AccessToken: output.AccessToken, TokenType: oidc.BearerToken,
		ExpiresIn: int64(token.ExpiresAt().Sub(token.IssuedAt()).Seconds()), Scope: token.Scopes().String(),
		IDToken: output.IDToken, RefreshToken: output.RefreshToken,
	}), nil
}

// refuseOtherResources refuses resource (RFC 8707 §2.2) for any API but the auth app's own, which the
// tokens of a sign-in are for: ignoring it would answer a token that the other API refuses.
func (s *Server) refuseOtherResources(form url.Values) error {
	for _, resource := range form["resource"] {
		if resource != "" && resource != s.issuer+"/api" {
			return oidc.ErrInvalidTarget().
				WithDescription("The token is for %s/api only. For another API, exchange the access token with grant_type %s.", s.issuer, oidc.GrantTypeTokenExchange)
		}
	}
	return nil
}

// TokenExchange trades the access token an app got for a person for one of another app's API (RFC 8693,
// ADR-010 §2.1). The parameters are read from the body only, as in JWTProfile.
func (s *Server) TokenExchange(ctx context.Context, r *op.ClientRequest[oidc.TokenExchangeRequest]) (*op.Response, error) {
	sent := r.Client.(credentials)
	in := app.ExchangeAccessTokenInput{ClientID: sent.id, ClientSecret: sent.secret}
	var subjectTokenType, requestedTokenType string
	for name, value := range map[string]*string{
		"subject_token": &in.SubjectToken, "scope": &in.Scope,
		"subject_token_type": &subjectTokenType, "requested_token_type": &requestedTokenType,
	} {
		v, err := single(r.PostForm, name)
		if err != nil {
			return nil, err
		}
		*value = v
	}
	switch {
	case subjectTokenType != string(oidc.AccessTokenType):
		return nil, oidc.ErrInvalidRequest().WithDescription("subject_token_type must be %s.", oidc.AccessTokenType)
	case requestedTokenType != "" && requestedTokenType != string(oidc.AccessTokenType):
		return nil, oidc.ErrInvalidRequest().WithDescription("requested_token_type must be %s.", oidc.AccessTokenType)
	case r.PostForm.Get("actor_token") != "" || r.PostForm.Get("actor_token_type") != "":
		return nil, oidc.ErrInvalidRequest().WithDescription("actor_token is not supported.")
	case r.PostForm.Get("audience") != "":
		return nil, oidc.ErrInvalidRequest().WithDescription("Name the API with resource, not audience.")
	case len(r.PostForm["resource"]) > 1:
		return nil, oidc.ErrInvalidTarget().WithDescription("Send only one resource.")
	}
	in.Resource = r.PostForm.Get("resource")
	output, err := s.usecases.ExchangeAccessTokenUsecase.Run(ctx, in)
	switch {
	case errors.Is(err, app.ErrClientNotAuthenticated):
		return nil, unauthenticated(oidc.ErrInvalidClient().WithParent(err).
			WithDescription("Send the client_id of an app that signs people in, with an active client_secret."))
	case errors.Is(err, app.ErrPublicClient):
		return nil, oidc.ErrUnauthorizedClient().WithParent(err).WithDescription("Only confidential apps may exchange tokens.")
	case errors.Is(err, app.ErrSubjectTokenInvalid):
		// Not invalid_grant: RFC 8693 §2.2.2.
		return nil, oidc.ErrInvalidRequest().WithParent(err).
			WithDescription("subject_token must be an unexpired access token issued to this client_id for a person whose sign-in goes on. Refresh the tokens and try again.")
	case errors.Is(err, app.ErrUnknownResource):
		return nil, oidc.ErrInvalidTarget().WithParent(err).WithDescription("resource must be the identifier of an API.")
	case errors.Is(err, app.ErrAPINotGranted):
		return nil, oidc.ErrInvalidTarget().WithParent(err).
			WithDescription("The app may not use the API for this person. Ask for it with resource when signing the person in.")
	case errors.Is(err, app.ErrScopeNotGranted):
		return nil, oidc.ErrInvalidScope().WithParent(err).WithDescription("Ask only for scopes of the API that the app was granted.")
	case err != nil:
		return nil, serverError(ctx, err)
	}
	token := output.Token
	return op.NewResponse(tokenResponse{
		AccessToken: output.AccessToken, IssuedTokenType: oidc.AccessTokenType, TokenType: oidc.BearerToken,
		ExpiresIn: int64(token.ExpiresAt().Sub(token.IssuedAt()).Seconds()), Scope: token.Scopes().String(),
	}), nil
}

// JWTProfile is the JWT bearer grant (RFC 7523 §2.1), by which an app gets a token as its system
// user (ADR-026 §8). The parameters are read here, from the body only: the library does not know
// resource (RFC 8707), and takes them from the URL too. Descriptions are ASCII (RFC 6749 §5.2):
// standard clients fail on others.
func (s *Server) JWTProfile(ctx context.Context, r *op.Request[oidc.JWTProfileGrantRequest]) (*op.Response, error) {
	assertion, err := single(r.PostForm, "assertion")
	if err != nil {
		return nil, err
	}
	scope, err := single(r.PostForm, "scope")
	if err != nil {
		return nil, err
	}
	if len(r.PostForm["resource"]) > 1 {
		return nil, oidc.ErrInvalidTarget().WithDescription("Send only one resource.")
	}
	output, err := s.usecases.IssueSystemUserTokenUsecase.Run(ctx, app.IssueSystemUserTokenInput{
		Assertion: assertion, Resource: r.PostForm.Get("resource"), Scope: scope,
	})
	switch {
	case errors.Is(err, app.ErrInvalidAssertion):
		return nil, oidc.ErrInvalidGrant().WithParent(err).
			WithDescription("The assertion could not be verified. Sign it with the key of an approved app and check iss, aud and exp.")
	case errors.Is(err, app.ErrSystemUserNotUsable):
		return nil, oidc.ErrInvalidGrant().WithParent(err).
			WithDescription("sub must be an active system user of the app.")
	case errors.Is(err, app.ErrUnknownResource):
		return nil, oidc.ErrInvalidTarget().WithParent(err).WithDescription("resource must be the identifier of an API.")
	case errors.Is(err, app.ErrScopeNotAssigned):
		return nil, oidc.ErrInvalidScope().WithParent(err).
			WithDescription("Ask only for scopes that are assigned to the system user and in effect.")
	case err != nil:
		return nil, serverError(ctx, err)
	}
	token := output.Token
	return op.NewResponse(tokenResponse{
		AccessToken: output.AccessToken, TokenType: oidc.BearerToken,
		ExpiresIn: int64(token.ExpiresAt().Sub(token.IssuedAt()).Seconds()), Scope: token.Scopes().String(),
	}), nil
}

// unauthenticated answers invalid_client with 401 (RFC 6749 §5.2).
func unauthenticated(e *oidc.Error) error { return op.AsStatusError(e, http.StatusUnauthorized) }

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	// IssuedTokenType is for a token exchange alone (RFC 8693 §2.2.1).
	IssuedTokenType oidc.TokenType `json:"issued_token_type,omitempty"`
	TokenType       string         `json:"token_type"`
	ExpiresIn       int64          `json:"expires_in"`
	Scope           string         `json:"scope"`
	IDToken         string         `json:"id_token,omitempty"`
	RefreshToken    string         `json:"refresh_token,omitempty"`
}

// single reads a parameter that may be sent once (RFC 6749 §3.2).
func single(form url.Values, name string) (string, error) {
	if len(form[name]) > 1 {
		return "", oidc.ErrInvalidRequest().WithDescription("Send only one %s.", name)
	}
	return form.Get(name), nil
}
