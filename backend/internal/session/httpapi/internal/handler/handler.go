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

type Usecases struct {
	StartSignInUsecase              *app.StartSignInUsecase
	IssueTokensUsecase              *app.IssueTokensUsecase
	AuthenticateUsecase             *app.AuthenticateUsecase
	RefreshTokensUsecase            *app.RefreshTokensUsecase
	SignOutUsecase                  *app.SignOutUsecase
	GetLegacyJWKSUsecase            *app.GetLegacyJWKSUsecase
	IssueApplicationTokensUsecase   *app.IssueApplicationTokensUsecase
	RefreshApplicationTokensUsecase *app.RefreshApplicationTokensUsecase
	ListApplicationSessionsUsecase  *app.ListApplicationSessionsUsecase
	RemoveMySessionUsecase          *app.RemoveMySessionUsecase
}

type Handler struct {
	usecases Usecases
}

func NewHandler(usecases Usecases) *Handler { return &Handler{usecases: usecases} }

func (h *Handler) authenticate(c *gin.Context, accessToken, audience string) (*app.Principal, error) {
	output, err := h.usecases.AuthenticateUsecase.Run(c, app.AuthenticateInput{AccessToken: accessToken, Audience: audience})
	return output.Principal, err
}

func (h *Handler) refreshTokens(c *gin.Context, refreshToken string) (*app.Tokens, error) {
	output, err := h.usecases.RefreshTokensUsecase.Run(c, app.RefreshTokensInput{RefreshToken: refreshToken, SignInKey: httpx.Cookie(c, SignInCookie)})
	return output.Tokens, err
}

func (h *Handler) Register(api *gin.RouterGroup) {
	api.GET("/auth/sign-in", h.RequireSignIn(), h.signInStatus)
	api.DELETE("/auth/sign-in", h.signOut)
	api.POST("/auth/refresh", h.refresh)
	api.GET("/auth/sign-in-from-token", h.signInFromToken)
	api.GET("/tokens/jwks", h.jwks)
	h.registerTokens(api)
}

// RequireSignIn refreshes an expired access token with the refresh token and updates the cookies.
func (h *Handler) RequireSignIn() gin.HandlerFunc {
	return func(c *gin.Context) {
		noteCookie(c)
		access, refresh := httpx.Cookie(c, "access_token"), httpx.Cookie(c, "refresh_token")
		if access == "" || refresh == "" {
			errmap.Write(c, app.ErrNotSignedIn)
			return
		}
		p, err := h.authenticate(c, access, "")
		if errors.Is(err, app.ErrAccessTokenExpired) {
			var tokens *app.Tokens
			if tokens, err = h.refreshTokens(c, refresh); err == nil {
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

// RequireAccessToken checks only the access token cookie, without auto refresh.
func (h *Handler) RequireAccessToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		noteCookie(c)
		p, err := h.authenticate(c, httpx.Cookie(c, "access_token"), "")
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

// noteCookie names the sign-in cookie in the request log.
func noteCookie(c *gin.Context) {
	if httpx.Cookie(c, "access_token") != "" {
		httpx.SetCredentials(c, httpx.CookieCredentials)
	}
}

// StartSession is used by the account context once the password is accepted (sign-in, sign-up
// and a change of the password).
func (h *Handler) StartSession(c *gin.Context, accountID int64) error {
	output, err := h.usecases.StartSignInUsecase.Run(c, app.StartSignInInput{AccountID: accountID})
	if err != nil {
		return err
	}
	setTokenCookies(c, output.Tokens)
	if output.SignInKey != "" {
		httpx.SetCookie(c, SignInCookie, output.SignInKey, time.Time{})
	}
	return nil
}

// ReissueTokens is used by the account context when the tokens must carry a change of the signed-in
// user (the verified email). The sign-in stays the same.
func (h *Handler) ReissueTokens(c *gin.Context, accountID int64) error {
	output, err := h.usecases.IssueTokensUsecase.Run(c, app.IssueTokensInput{AccountID: accountID})
	if err != nil {
		return err
	}
	setTokenCookies(c, output.Tokens)
	return nil
}

func (h *Handler) signInStatus(c *gin.Context) {
	claims, _ := c.MustGet(claimsKey).(map[string]any)
	c.JSON(http.StatusOK, newSignInStatus(claims))
}

func (h *Handler) signOut(c *gin.Context) {
	err := h.usecases.SignOutUsecase.Run(c, app.SignOutInput{
		RefreshToken: httpx.Cookie(c, "refresh_token"), SignInKey: httpx.Cookie(c, SignInCookie),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	httpx.DeleteCookie(c, "access_token")
	httpx.DeleteCookie(c, "refresh_token")
	if httpx.Cookie(c, SignInCookie) != "" {
		httpx.DeleteCookie(c, SignInCookie)
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) refresh(c *gin.Context) {
	tokens, err := h.refreshTokens(c, httpx.Cookie(c, "refresh_token"))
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
	p, err := h.authenticate(c, credentials, usecase)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, newTokenPayload(p.Claims))
}

func (h *Handler) jwks(c *gin.Context) {
	output, err := h.usecases.GetLegacyJWKSUsecase.Run(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": output.Keys})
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

// signInStatus: the field order shows in the answer.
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

// SignInCookie holds the sign-in key (ADR-027 §1). Only with OIDC_ENABLED.
const SignInCookie = "sign_in"
