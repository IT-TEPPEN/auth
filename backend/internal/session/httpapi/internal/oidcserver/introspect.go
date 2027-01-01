package oidcserver

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/IT-TEPPEN/auth/internal/session/app"
)

// oauth2 is the /oauth2 group.
func (s *Server) RegisterIntrospect(oauth2 *gin.RouterGroup) {
	oauth2.POST(strings.TrimPrefix(IntrospectionPath, "/oauth2"), s.fromApp)
}

// Introspect tells an API what the temporary token it was called with allows now (RFC 7662, RFC 9396
// §9.2, ADR-015). The parameters are read from the body only, as in JWTProfile.
func (s *Server) Introspect(ctx context.Context, r *op.Request[op.IntrospectionRequest]) (*op.Response, error) {
	in := app.IntrospectTemporaryTokenInput{ClientID: r.Data.ClientID}
	for name, value := range map[string]*string{"client_assertion": &in.ClientAssertion, "token": &in.Token} {
		v, err := single(r.PostForm, name)
		if err != nil {
			return nil, err
		}
		*value = v
	}
	output, err := s.usecases.IntrospectTemporaryTokenUsecase.Run(ctx, in)
	switch {
	case errors.Is(err, app.ErrClientNotAuthenticated):
		return nil, unverifiedAssertion(err)
	case err != nil:
		return nil, serverError(ctx, err)
	case output.Active == nil:
		return op.NewResponse(&oidc.IntrospectionResponse{}), nil
	}
	token := output.Active.Token.AccessToken()
	return op.NewResponse(&oidc.IntrospectionResponse{
		Active: true, Issuer: s.issuer, Subject: token.Subject().String(), ClientID: token.Client().String(),
		Audience: oidc.Audience{token.Audience().String()}, TokenType: oidc.BearerToken, JWTID: token.JWTID().String(),
		IssuedAt: oidc.FromTime(token.IssuedAt()), Expiration: oidc.FromTime(token.ExpiresAt()),
		Scope:  strings.Fields(output.Active.SystemUserScopes.String()),
		Claims: map[string]any{"authorization_details": output.Active.Token.AuthorizationDetails()},
	}), nil
}
