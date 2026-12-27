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
		s.routes(c)
	})
}

// VerifyClient refuses the grants that begin with the client: none is served yet.
func (s *Server) VerifyClient(context.Context, *op.Request[op.ClientCredentials]) (op.Client, error) {
	return nil, oidc.ErrUnsupportedGrantType()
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

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
}

// single reads a parameter that may be sent once (RFC 6749 §3.2).
func single(form url.Values, name string) (string, error) {
	if len(form[name]) > 1 {
		return "", oidc.ErrInvalidRequest().WithDescription("Send only one %s.", name)
	}
	return form.Get(name), nil
}
