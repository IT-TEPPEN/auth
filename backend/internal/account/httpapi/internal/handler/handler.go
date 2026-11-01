// Package handler は、account の HTTP のエンドポイント（サインアップ、サインイン、ユーザー作成、
// メールアドレス検証、パスワード再設定・変更）をまとめる。import してよいのは errmap と、ほかの層の入り口だけ。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/account/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// SessionStarter は、サインインしたアカウントのトークンを発行し、Cookie に書く（session コンテキストにつなぐポート）。
type SessionStarter interface {
	StartSession(c *gin.Context, accountID int64) error
}

// Guards は、サインインを確かめるミドルウェア（session コンテキストにつなぐポート）。
type Guards struct {
	// RequireSignIn は、Cookie のトークンで確かめる（期限切れなら自動でリフレッシュする）。
	RequireSignIn gin.HandlerFunc
	// RequireAccessToken は、アクセストークンの Cookie だけで確かめる。
	RequireAccessToken gin.HandlerFunc
}

// Handler は account の HTTP の入り口。
type Handler struct {
	svc      *app.Service
	sessions SessionStarter
	guards   Guards
}

// NewHandler は Handler を作る。
func NewHandler(svc *app.Service, sessions SessionStarter, guards Guards) *Handler {
	return &Handler{svc: svc, sessions: sessions, guards: guards}
}

// Register は API を登録する。
func (h *Handler) Register(api *gin.RouterGroup) {
	g := api.Group("/auth")
	g.POST("/sign-up", h.signUp)
	g.POST("/sign-in", h.signIn)
	g.POST("/users", h.guards.RequireSignIn, h.createUser)
	g.POST("/validate-code", h.guards.RequireSignIn, h.sendVerificationCode)
	// Python 版と同じく、メールアドレス検証はアクセストークンだけで確かめる（自動のリフレッシュはしない）
	g.POST("/validate-email", h.guards.RequireAccessToken, h.verifyEmail)
	g.POST("/reset-password-send-url", h.sendResetLink)
	g.GET("/validate-code", h.exchangeResetCode)
	g.POST("/reset-password", h.resetPassword)
	g.PATCH("/password", h.guards.RequireSignIn, h.updatePassword)
}

func actor(c *gin.Context) app.Actor {
	p := httpx.PrincipalOf(c)
	return app.Actor{AccountID: p.AccountID, IsAdmin: p.IsAdmin}
}

func (h *Handler) signUp(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Required: true}, httpx.Field{Name: "email", Required: true})
	if !ok {
		return
	}
	a, err := h.svc.SignUp(c, httpx.Value(body, "email"), httpx.Value(body, "password"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if err := h.sessions.StartSession(c, a.ID().Int64()); err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, accountResponse(a))
}

func (h *Handler) signIn(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Required: true}, httpx.Field{Name: "email", Required: true})
	if !ok {
		return
	}
	ip, userAgent := httpx.Origin(c)
	a, err := h.svc.SignIn(c, httpx.Value(body, "email"), httpx.Value(body, "password"), app.Origin{IP: ip, UserAgent: userAgent})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if err := h.sessions.StartSession(c, a.ID().Int64()); err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

func (h *Handler) createUser(c *gin.Context) {
	body, ok := httpx.BindBody(c,
		httpx.Field{Name: "email", Nullable: true}, httpx.Field{Name: "employee_num", Nullable: true},
		httpx.Field{Name: "last_name", Nullable: true}, httpx.Field{Name: "first_name", Nullable: true},
		httpx.Field{Name: "phs_number", Nullable: true})
	if !ok {
		return
	}
	a, err := h.svc.CreateUser(c, actor(c), domain.NewUserInput{
		Email: body["email"],
		ProfileInput: domain.ProfileInput{
			EmployeeNum: body["employee_num"], LastName: body["last_name"],
			FirstName: body["first_name"], PhsNumber: body["phs_number"],
		},
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, accountResponse(a))
}

func (h *Handler) sendVerificationCode(c *gin.Context) {
	if err := h.svc.SendVerificationCode(c, actor(c)); err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

func (h *Handler) verifyEmail(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "code", Nullable: true})
	if !ok {
		return
	}
	a := actor(c)
	if err := h.svc.VerifyEmail(c, a, body["code"]); err != nil {
		errmap.Write(c, err)
		return
	}
	// 検証済みになったことをトークンに反映するため、発行し直す
	if err := h.sessions.StartSession(c, a.AccountID); err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

func (h *Handler) sendResetLink(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "email", Required: true})
	if !ok {
		return
	}
	if err := h.svc.SendPasswordResetLink(c, httpx.Value(body, "email")); err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

func (h *Handler) exchangeResetCode(c *gin.Context) {
	next, expiresAt, err := h.svc.ExchangeResetCode(c, c.Query("code"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	httpx.SetCookie(c, "reset_token", next, expiresAt)
	c.JSON(http.StatusOK, nil)
}

func (h *Handler) resetPassword(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Required: true})
	if !ok {
		return
	}
	if err := h.svc.ResetPassword(c, httpx.Cookie(c, "reset_token"), httpx.Value(body, "password")); err != nil {
		errmap.Write(c, err)
		return
	}
	httpx.DeleteCookie(c, "reset_token")
	c.JSON(http.StatusCreated, nil)
}

func (h *Handler) updatePassword(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Nullable: true}, httpx.Field{Name: "new_password", Nullable: true})
	if !ok {
		return
	}
	if err := h.svc.UpdatePassword(c, actor(c), body["password"], body["new_password"]); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// accountResponse は、作ったアカウントの応答（Python 版の ReadAuthBase）。
func accountResponse(a *domain.Account) gin.H {
	return gin.H{"user_id": a.ID().Int64(), "email": a.Email().String(), "validated": a.EmailVerified()}
}
