package oidcserver

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// oauth2 is the /oauth2 group. The token is taken from the Authorization header or, with POST, the
// form (OIDC Core §5.3.1).
func (s *Server) RegisterUserinfo(oauth2 *gin.RouterGroup) {
	handle := func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, httpx.MaxBodyBytes)
		c.Writer = bearerChallenging{c.Writer}
		s.routes(c)
	}
	path := strings.TrimPrefix(UserinfoPath, "/oauth2")
	oauth2.GET(path, handle)
	oauth2.POST(path, handle)
}

// bearerChallenging adds the challenge to a refused token (RFC 6750 §3). The library has no error
// types of its own for these.
type bearerChallenging struct{ gin.ResponseWriter }

func (w bearerChallenging) WriteHeader(status int) {
	switch status {
	case http.StatusUnauthorized:
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
	case http.StatusForbidden:
		w.Header().Set("WWW-Authenticate", `Bearer error="insufficient_scope", scope="openid"`)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (s *Server) UserInfo(ctx context.Context, r *op.Request[oidc.UserInfoRequest]) (*op.Response, error) {
	output, err := s.usecases.ReadUserInfoUsecase.Run(ctx, app.ReadUserInfoInput{AccessToken: r.Data.AccessToken})
	switch {
	case errors.Is(err, app.ErrInvalidAccessToken), errors.Is(err, app.ErrAccessTokenExpired):
		return nil, op.AsStatusError(&oidc.Error{ErrorType: "invalid_token", Description: err.Error()}, http.StatusUnauthorized)
	case errors.Is(err, domain.ErrOpenIDScopeRequired):
		return nil, op.AsStatusError(&oidc.Error{ErrorType: "insufficient_scope", Description: err.Error()}, http.StatusForbidden)
	case err != nil:
		return nil, serverError(ctx, err)
	}
	return op.NewResponse(output.Claims), nil
}
