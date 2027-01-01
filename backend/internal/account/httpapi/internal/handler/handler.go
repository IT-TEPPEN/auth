// Package handler serves the account part of /api/auth. It may import errmap and other layers' entry points only.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/account/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type SessionStarter interface {
	StartSession(c *gin.Context, accountID int64) error
	ReissueTokens(c *gin.Context, accountID int64) error
}

type Guards struct {
	// RequireSignIn refreshes expired tokens automatically.
	RequireSignIn gin.HandlerFunc
	// RequireAccessToken checks only the access token cookie.
	RequireAccessToken gin.HandlerFunc
	// ReadUsers and ReadOrganizations take an access token in the Authorization header. A call without
	// one passes unless API_AUTH_REQUIRED asks for a sign-in.
	ReadUsers, ReadOrganizations gin.HandlerFunc
}

type Usecases struct {
	ListUsersUsecase            *app.ListUsersUsecase
	GetUserUsecase              *app.GetUserUsecase
	RegisterProfileUsecase      *app.RegisterProfileUsecase
	UpdateProfileUsecase        *app.UpdateProfileUsecase
	SetAdminUsecase             *app.SetAdminUsecase
	AssignOrganizationUsecase   *app.AssignOrganizationUsecase
	UnassignOrganizationUsecase *app.UnassignOrganizationUsecase

	SendPasswordResetLinkUsecase *app.SendPasswordResetLinkUsecase
	ExchangeResetCodeUsecase     *app.ExchangeResetCodeUsecase
	ResetPasswordUsecase         *app.ResetPasswordUsecase
	UpdatePasswordUsecase        *app.UpdatePasswordUsecase
	SendVerificationCodeUsecase  *app.SendVerificationCodeUsecase
	VerifyEmailUsecase           *app.VerifyEmailUsecase

	SignUpUsecase     *app.SignUpUsecase
	SignInUsecase     *app.SignInUsecase
	CreateUserUsecase *app.CreateUserUsecase

	SetUserActiveUsecase *app.SetUserActiveUsecase
	DeleteUserUsecase    *app.DeleteUserUsecase
}

type Handler struct {
	usecases Usecases
	sessions SessionStarter
	guards   Guards
}

func NewHandler(usecases Usecases, sessions SessionStarter, guards Guards) *Handler {
	return &Handler{usecases: usecases, sessions: sessions, guards: guards}
}

func (h *Handler) Register(api *gin.RouterGroup) {
	g := api.Group("/auth")
	g.POST("/sign-up", h.signUp)
	g.POST("/sign-in", h.signIn)
	g.POST("/users", h.guards.RequireSignIn, h.createUser)
	g.POST("/validate-code", h.guards.RequireSignIn, h.sendVerificationCode)
	// Email verification checks only the access token (no auto refresh).
	g.POST("/validate-email", h.guards.RequireAccessToken, h.verifyEmail)
	g.POST("/reset-password-send-url", h.sendResetLink)
	g.GET("/validate-code", h.exchangeResetCode)
	g.POST("/reset-password", h.resetPassword)
	g.PATCH("/password", h.guards.RequireSignIn, h.updatePassword)

	h.registerUsers(api)
}

func (h *Handler) signUp(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Required: true}, httpx.Field{Name: "email", Required: true})
	if !ok {
		return
	}
	out, err := h.usecases.SignUpUsecase.Run(c, app.SignUpInput{Email: httpx.Value(body, "email"), Password: httpx.Value(body, "password")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if err := h.sessions.StartSession(c, out.Account.ID().Int64()); err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, accountResponse(out.Account))
}

func (h *Handler) signIn(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Required: true}, httpx.Field{Name: "email", Required: true})
	if !ok {
		return
	}
	ip, userAgent := httpx.Origin(c)
	out, err := h.usecases.SignInUsecase.Run(c, app.SignInInput{
		Email: httpx.Value(body, "email"), Password: httpx.Value(body, "password"), Origin: app.Origin{IP: ip, UserAgent: userAgent},
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if err := h.sessions.StartSession(c, out.AccountID.Int64()); err != nil {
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
	out, err := h.usecases.CreateUserUsecase.Run(c, app.CreateUserInput{
		Actor: httpx.PrincipalOf(c),
		Email: body["email"],
		ProfileInput: app.ProfileInput{
			EmployeeNum: body["employee_num"], LastName: body["last_name"],
			FirstName: body["first_name"], PhsNumber: body["phs_number"],
		},
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, accountResponse(out.Account))
}

func (h *Handler) sendVerificationCode(c *gin.Context) {
	err := h.usecases.SendVerificationCodeUsecase.Run(c, app.SendVerificationCodeInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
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
	a := httpx.PrincipalOf(c)
	if err := h.usecases.VerifyEmailUsecase.Run(c, app.VerifyEmailInput{Actor: a, Code: body["code"]}); err != nil {
		errmap.Write(c, err)
		return
	}
	// Reissue the tokens so that they carry the verified flag.
	if err := h.sessions.ReissueTokens(c, a.AccountID()); err != nil {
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
	err := h.usecases.SendPasswordResetLinkUsecase.Run(c, app.SendPasswordResetLinkInput{Email: httpx.Value(body, "email")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, nil)
}

func (h *Handler) exchangeResetCode(c *gin.Context) {
	output, err := h.usecases.ExchangeResetCodeUsecase.Run(c, app.ExchangeResetCodeInput{Code: c.Query("code")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	httpx.SetCookie(c, "reset_token", output.Token, output.ExpiresAt)
	c.JSON(http.StatusOK, nil)
}

func (h *Handler) resetPassword(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "password", Required: true})
	if !ok {
		return
	}
	err := h.usecases.ResetPasswordUsecase.Run(c, app.ResetPasswordInput{
		Token: httpx.Cookie(c, "reset_token"), Password: httpx.Value(body, "password"),
	})
	if err != nil {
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
	actor := httpx.PrincipalOf(c)
	err := h.usecases.UpdatePasswordUsecase.Run(c, app.UpdatePasswordInput{
		Actor: actor, Current: body["password"], New: body["new_password"],
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	// The browser's own session was revoked with the others; it goes on with a new one.
	if err := h.sessions.StartSession(c, actor.AccountID()); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func accountResponse(a *domain.Account) gin.H {
	return gin.H{"user_id": a.ID().Int64(), "email": a.Email().String(), "validated": a.EmailVerified()}
}
