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
)

// legacyCookies are the screen's tokens (ADR-027 §3), which the sign-out deletes as the screen's does.
var legacyCookies = []string{"access_token", "refresh_token"}

// RegisterEndSession serves RP-Initiated Logout with GET alone: the browser is sent the sign-in
// cookie, which is SameSite=Lax, only when it follows a link. oauth2 is the /oauth2 group.
func (s *Server) RegisterEndSession(oauth2 *gin.RouterGroup) {
	oauth2.GET(strings.TrimPrefix(EndSessionPath, "/oauth2"), noStore, s.routes)
}

// EndSession sends the browser back to the post_logout_redirect_uri, or to the screen if the app sent
// none. A request it refuses gets an error page: nothing vouches for the redirect.
func (s *Server) EndSession(ctx context.Context, r *op.Request[oidc.EndSessionRequest]) (*op.Redirect, error) {
	cookies := &http.Request{Header: r.Header}
	cookie := func(name string) string {
		c, err := cookies.Cookie(name)
		if err != nil {
			return ""
		}
		return c.Value
	}
	output, err := s.usecases.EndSessionUsecase.Run(ctx, app.EndSessionInput{
		IDTokenHint: r.Data.IdTokenHint, ClientID: r.Data.ClientID,
		PostLogoutRedirectURI: r.Data.PostLogoutRedirectURI, State: r.Data.State,
		RefreshToken: cookie("refresh_token"), SignInKey: cookie(s.signInCookie),
	})
	switch {
	case errors.Is(err, app.ErrIDTokenHintRequired), errors.Is(err, app.ErrIDTokenHintInvalid),
		errors.Is(err, app.ErrPostLogoutRedirectURINotRegistered):
		return nil, oidc.ErrInvalidRequest().WithDescription("%s", err.Error())
	case err != nil:
		return nil, serverError(ctx, err)
	}
	to := output.RedirectURI
	if to == "" {
		to = s.issuer + "/"
	}
	redirect := op.NewRedirect(to)
	if output.SignedOut {
		redirect.Header = http.Header{}
		for _, name := range append(legacyCookies, s.signInCookie) {
			redirect.Header.Add("Set-Cookie", httpx.DeletedCookie(name))
		}
	}
	return redirect, nil
}
