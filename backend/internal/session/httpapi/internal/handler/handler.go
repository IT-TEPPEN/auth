// Package handler serves the session endpoints and the sign-in middlewares used by other contexts.
// It may import errmap and other layers' entry points only.
package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

type Handler struct {
	svc *app.Service
}

func NewHandler(svc *app.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(api *gin.RouterGroup) {
	api.GET("/auth/sign-in", h.RequireSignIn(), h.signInStatus)
	api.DELETE("/auth/sign-in", h.signOut)
	api.POST("/auth/refresh", h.refresh)
	api.GET("/auth/sign-in-from-token", h.signInFromToken)
	api.GET("/tokens/jwks", h.jwks)
	h.registerTokens(api)
}

// RequireSignIn refreshes an expired access token with the refresh token and updates the cookies,
// as the Python version does.
func (h *Handler) RequireSignIn() gin.HandlerFunc {
	return func(c *gin.Context) {
		access, refresh := httpx.Cookie(c, "access_token"), httpx.Cookie(c, "refresh_token")
		if access == "" || refresh == "" {
			errmap.Write(c, app.ErrNotSignedIn)
			return
		}
		p, err := h.svc.Authenticate(c, access, "")
		if errors.Is(err, app.ErrAccessTokenExpired) {
			var tokens *app.Tokens
			if tokens, err = h.svc.Refresh(c, refresh); err == nil {
				setTokenCookies(c, tokens)
				p = tokens.Principal
			}
		}
		if err == nil {
			err = setPrincipal(c, p)
		}
		if err != nil {
			errmap.Write(c, err)
			return
		}
		c.Next()
	}
}

// RequireAccessToken checks only the access token cookie, without auto refresh,
// like POST /api/auth/validate-email in the Python version.
func (h *Handler) RequireAccessToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := h.svc.Authenticate(c, httpx.Cookie(c, "access_token"), "")
		if err == nil {
			err = setPrincipal(c, p)
		}
		if err != nil {
			errmap.Write(c, err)
			return
		}
		c.Next()
	}
}

// StartSession is used by the account context after sign-in and sign-up.
func (h *Handler) StartSession(c *gin.Context, accountID int64) error {
	tokens, err := h.svc.Issue(c, accountID)
	if err != nil {
		return err
	}
	setTokenCookies(c, tokens)
	return nil
}

func (h *Handler) signInStatus(c *gin.Context) {
	claims, _ := c.MustGet(claimsKey).(map[string]any)
	c.JSON(http.StatusOK, newSignInStatus(claims))
}

func (h *Handler) signOut(c *gin.Context) {
	if err := h.svc.SignOut(c, httpx.Cookie(c, "refresh_token")); err != nil {
		errmap.Write(c, err)
		return
	}
	httpx.DeleteCookie(c, "access_token")
	httpx.DeleteCookie(c, "refresh_token")
	c.Status(http.StatusNoContent)
}

func (h *Handler) refresh(c *gin.Context) {
	tokens, err := h.svc.Refresh(c, httpx.Cookie(c, "refresh_token"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	setTokenCookies(c, tokens)
	c.JSON(http.StatusCreated, nil)
}

// signInFromToken lets other applications check a Bearer token.
func (h *Handler) signInFromToken(c *gin.Context) {
	credentials, ok := bearer(c)
	if !ok {
		return
	}
	usecase, ok := httpx.QueryRequired(c, "usecase")
	if !ok {
		return
	}
	p, err := h.svc.Authenticate(c, credentials, usecase)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, newTokenPayload(p.Claims))
}

func (h *Handler) jwks(c *gin.Context) {
	keys, err := h.svc.JWKS(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": keys})
}

func setTokenCookies(c *gin.Context, t *app.Tokens) {
	httpx.SetCookie(c, "access_token", t.AccessToken, time.Time{})
	httpx.SetCookie(c, "refresh_token", t.RefreshToken, time.Time{})
}

// claimsKey keeps the access token's claims for the sign-in status endpoint; other contexts read
// only the principal.
const claimsKey = "session.claims"

// setPrincipal accepts only users: a token without a user ID, such as a system user's access token
// whose aud names this application, is an invalid access token on the cookie routes (ADR-019).
func setPrincipal(c *gin.Context, p *app.Principal) error {
	who, err := principal.User(p.AccountID, p.IsAdmin)
	if err != nil {
		return app.ErrInvalidAccessToken
	}
	httpx.SetPrincipal(c, who)
	c.Set(claimsKey, p.Claims)
	return nil
}

// signInStatus has the fields and order of ResAccessTokenPayload in the Python version.
type signInStatus struct {
	ID                   any `json:"id"`
	EmployeeNum          any `json:"employee_num"`
	Name                 any `json:"name"`
	LastName             any `json:"last_name"`
	FirstName            any `json:"first_name"`
	PhsNumber            any `json:"phs_number"`
	Email                any `json:"email"`
	Validated            any `json:"validated"`
	Initialized          any `json:"initialized"`
	IsAdmin              any `json:"is_admin"`
	OrganizationID       any `json:"organization_id"`
	OrganizationName     any `json:"organization_name"`
	OrganizationFullName any `json:"organization_full_name"`
	Iss                  any `json:"iss"`
	Aud                  any `json:"aud"`
	Iat                  any `json:"iat"`
	Exp                  any `json:"exp"`
}

func newSignInStatus(c map[string]any) signInStatus {
	return signInStatus{
		ID: number(c["id"]), EmployeeNum: c["employee_num"], Name: c["name"], LastName: c["last_name"],
		FirstName: c["first_name"], PhsNumber: c["phs_number"], Email: c["email"], Validated: c["validated"],
		Initialized: c["initialized"], IsAdmin: c["is_admin"], OrganizationID: number(c["organization_id"]),
		OrganizationName: c["organization_name"], OrganizationFullName: c["organization_full_name"],
		Iss: c["iss"], Aud: c["aud"], Iat: number(c["iat"]), Exp: number(c["exp"]),
	}
}

// tokenPayload has the fields of AccessTokenPayloadEntity in the Python version.
type tokenPayload struct {
	ID                   any    `json:"id"`
	EmployeeNum          any    `json:"employee_num"`
	LastName             any    `json:"last_name"`
	FirstName            any    `json:"first_name"`
	PhsNumber            any    `json:"phs_number"`
	Email                any    `json:"email"`
	Validated            any    `json:"validated"`
	IsAdmin              any    `json:"is_admin"`
	OrganizationID       any    `json:"organization_id"`
	OrganizationName     any    `json:"organization_name"`
	OrganizationFullName any    `json:"organization_full_name"`
	Iss                  any    `json:"iss"`
	Aud                  any    `json:"aud"`
	Iat                  any    `json:"iat"`
	Exp                  any    `json:"exp"`
	DtIat                string `json:"dt_iat"`
	DtExp                string `json:"dt_exp"`
	Name                 any    `json:"name"`
	Initialized          any    `json:"initialized"`
}

func newTokenPayload(c map[string]any) tokenPayload {
	s := newSignInStatus(c)
	iat, _ := domain.Int64Claim(c, "iat")
	exp, _ := domain.Int64Claim(c, "exp")
	return tokenPayload{
		ID: s.ID, EmployeeNum: s.EmployeeNum, LastName: s.LastName, FirstName: s.FirstName, PhsNumber: s.PhsNumber,
		Email: s.Email, Validated: s.Validated, IsAdmin: s.IsAdmin, OrganizationID: s.OrganizationID,
		OrganizationName: s.OrganizationName, OrganizationFullName: s.OrganizationFullName,
		Iss: s.Iss, Aud: s.Aud, Iat: s.Iat, Exp: s.Exp,
		DtIat: httpx.Timestamp(time.Unix(iat, 0)), DtExp: httpx.Timestamp(time.Unix(exp, 0)),
		Name: s.Name, Initialized: s.Initialized,
	}
}

// number writes JWT numbers (float64) as integers.
func number(v any) any {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return v
}
