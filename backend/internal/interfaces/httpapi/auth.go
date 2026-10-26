package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/application/auth"
	"github.com/IT-TEPPEN/auth/internal/domain/account"
	"github.com/IT-TEPPEN/auth/internal/domain/session"
)

type authHandler struct {
	svc *auth.Service
}

func (h *authHandler) register(api *gin.RouterGroup) {
	g := api.Group("/auth")
	g.POST("/sign-up", h.signUp)
	g.POST("/sign-in", h.signIn)
	g.GET("/sign-in", h.signInStatus)
	g.DELETE("/sign-in", h.signOut)
	g.GET("/sign-in-from-token", h.signInFromToken)
	g.POST("/refresh", h.refresh)
	g.POST("/users", h.createUser)
	g.POST("/validate-code", h.sendValidationCode)
	g.POST("/validate-email", h.verifyEmail)
	g.POST("/reset-password-send-url", h.sendResetLink)
	g.GET("/validate-code", h.exchangeResetCode)
	g.POST("/reset-password", h.resetPassword)
	g.PATCH("/password", h.updatePassword)
}

// signedIn は、Cookie のトークンでサインイン中のユーザーを確かめる。
// アクセストークンの期限が切れていれば、リフレッシュトークンで新しいトークンを発行し、Cookie を更新する（Python 版と同じ）。
func (h *authHandler) signedIn(c *gin.Context) (*auth.Actor, bool) {
	access, refresh := cookie(c, "access_token"), cookie(c, "refresh_token")
	if access == "" || refresh == "" {
		writeError(c, auth.ErrNotSignedIn)
		return nil, false
	}
	actor, err := h.svc.Authenticate(c, access, "")
	if err == nil {
		return actor, true
	}
	if !errors.Is(err, auth.ErrAccessTokenExpired) {
		writeError(c, err)
		return nil, false
	}
	tokens, err := h.svc.Refresh(c, refresh)
	if err != nil {
		writeError(c, err)
		return nil, false
	}
	setTokenCookies(c, tokens)
	return tokens.Actor, true
}

func (h *authHandler) signUp(c *gin.Context) {
	body, ok := bindBody(c, bodyField{name: "password", required: true}, bodyField{name: "email", required: true})
	if !ok {
		return
	}
	a, tokens, err := h.svc.SignUp(c, value(body, "email"), value(body, "password"))
	if err != nil {
		writeError(c, err)
		return
	}
	setTokenCookies(c, tokens)
	c.JSON(http.StatusCreated, accountResponse(a))
}

func (h *authHandler) signIn(c *gin.Context) {
	body, ok := bindBody(c, bodyField{name: "password", required: true}, bodyField{name: "email", required: true})
	if !ok {
		return
	}
	tokens, err := h.svc.SignIn(c, value(body, "email"), value(body, "password"), requestInfo(c))
	if err != nil {
		writeError(c, err)
		return
	}
	setTokenCookies(c, tokens)
	c.JSON(http.StatusCreated, nil)
}

func (h *authHandler) signInStatus(c *gin.Context) {
	actor, ok := h.signedIn(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, newSignInStatus(actor.Claims))
}

func (h *authHandler) signOut(c *gin.Context) {
	if err := h.svc.SignOut(c, cookie(c, "refresh_token")); err != nil {
		writeError(c, err)
		return
	}
	deleteCookie(c, "access_token")
	deleteCookie(c, "refresh_token")
	c.Status(http.StatusNoContent)
}

// signInFromToken は、他のアプリが Bearer トークンでサインイン状態を確かめるためのもの。
func (h *authHandler) signInFromToken(c *gin.Context) {
	header := c.GetHeader("Authorization")
	scheme, credentials, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || credentials == "" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"detail": "Not authenticated"})
		return
	}
	usecase, ok := c.GetQuery("usecase")
	if !ok {
		unprocessable(c, []gin.H{{"type": "missing", "loc": []any{"query", "usecase"}, "msg": "Field required", "input": nil}})
		return
	}
	actor, err := h.svc.Authenticate(c, credentials, usecase)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, newTokenPayload(actor.Claims))
}

func (h *authHandler) refresh(c *gin.Context) {
	tokens, err := h.svc.Refresh(c, cookie(c, "refresh_token"))
	if err != nil {
		writeError(c, err)
		return
	}
	setTokenCookies(c, tokens)
	c.JSON(http.StatusCreated, nil)
}

func (h *authHandler) createUser(c *gin.Context) {
	actor, ok := h.signedIn(c)
	if !ok {
		return
	}
	body, ok := bindBody(c,
		bodyField{name: "email", nullable: true}, bodyField{name: "employee_num", nullable: true},
		bodyField{name: "last_name", nullable: true}, bodyField{name: "first_name", nullable: true},
		bodyField{name: "phs_number", nullable: true})
	if !ok {
		return
	}
	a, err := h.svc.CreateUser(c, actor, auth.CreateUserInput{
		Email: body["email"],
		ProfileInput: account.ProfileInput{
			EmployeeNum: body["employee_num"], LastName: body["last_name"],
			FirstName: body["first_name"], PhsNumber: body["phs_number"],
		},
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, accountResponse(a))
}

func (h *authHandler) sendValidationCode(c *gin.Context) {
	actor, ok := h.signedIn(c)
	if !ok {
		return
	}
	if err := h.svc.SendVerificationCode(c, actor); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

// verifyEmail は、Python 版と同じく、アクセストークンだけで確かめる（自動のリフレッシュはしない）。
func (h *authHandler) verifyEmail(c *gin.Context) {
	actor, err := h.svc.Authenticate(c, cookie(c, "access_token"), "")
	if err != nil {
		writeError(c, err)
		return
	}
	body, ok := bindBody(c, bodyField{name: "code", nullable: true})
	if !ok {
		return
	}
	if err := h.svc.VerifyEmail(c, actor, body["code"]); err != nil {
		writeError(c, err)
		return
	}
	tokens, err := h.svc.IssueTokens(c, actor.AccountID)
	if err != nil {
		writeError(c, err)
		return
	}
	setTokenCookies(c, tokens)
	c.JSON(http.StatusCreated, nil)
}

func (h *authHandler) sendResetLink(c *gin.Context) {
	body, ok := bindBody(c, bodyField{name: "email", required: true})
	if !ok {
		return
	}
	if err := h.svc.SendPasswordResetLink(c, value(body, "email")); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

func (h *authHandler) exchangeResetCode(c *gin.Context) {
	next, expiresAt, err := h.svc.ExchangeResetCode(c, c.Query("code"))
	if err != nil {
		writeError(c, err)
		return
	}
	setCookie(c, "reset_token", next, expiresAt)
	c.JSON(http.StatusOK, nil)
}

func (h *authHandler) resetPassword(c *gin.Context) {
	body, ok := bindBody(c, bodyField{name: "password", required: true})
	if !ok {
		return
	}
	if err := h.svc.ResetPassword(c, cookie(c, "reset_token"), value(body, "password")); err != nil {
		writeError(c, err)
		return
	}
	deleteCookie(c, "reset_token")
	c.JSON(http.StatusCreated, nil)
}

func (h *authHandler) updatePassword(c *gin.Context) {
	actor, ok := h.signedIn(c)
	if !ok {
		return
	}
	body, ok := bindBody(c, bodyField{name: "password", nullable: true}, bodyField{name: "new_password", nullable: true})
	if !ok {
		return
	}
	if err := h.svc.UpdatePassword(c, actor, body["password"], body["new_password"]); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// signInStatus は GET /api/auth/sign-in の応答（Python 版の ResAccessTokenPayload と同じ項目と順番）。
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

// tokenPayload は GET /api/auth/sign-in-from-token の応答（Python 版の AccessTokenPayloadEntity と同じ項目）。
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
	iat, _ := session.Int64Claim(c, "iat")
	exp, _ := session.Int64Claim(c, "exp")
	return tokenPayload{
		ID: s.ID, EmployeeNum: s.EmployeeNum, LastName: s.LastName, FirstName: s.FirstName, PhsNumber: s.PhsNumber,
		Email: s.Email, Validated: s.Validated, IsAdmin: s.IsAdmin, OrganizationID: s.OrganizationID,
		OrganizationName: s.OrganizationName, OrganizationFullName: s.OrganizationFullName,
		Iss: s.Iss, Aud: s.Aud, Iat: s.Iat, Exp: s.Exp,
		DtIat: time.Unix(iat, 0).UTC().Format(time.RFC3339), DtExp: time.Unix(exp, 0).UTC().Format(time.RFC3339),
		Name: s.Name, Initialized: s.Initialized,
	}
}

// number は、JWT の数値（float64）を整数として JSON に出す。
func number(v any) any {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return v
}

// accountResponse は、作ったアカウントの応答（Python 版の ReadAuthBase）。
func accountResponse(a *account.Account) gin.H {
	return gin.H{"user_id": int64(a.ID), "email": a.Email.String(), "validated": a.EmailVerified}
}
