package handler

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// clientAssertionType is the only client authentication the endpoints accept (RFC 7523 §2.2).
const clientAssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

type RegistrationsUsecases struct {
	RegisterKeyUsecase          *app.RegisterKeyUsecase
	PollRegistrationUsecase     *app.PollRegistrationUsecase
	GetRegistrationUsecase      *app.GetRegistrationUsecase
	RequestApprovalUsecase      *app.RequestApprovalUsecase
	ListApprovalRequestsUsecase *app.ListApprovalRequestsUsecase
	ApproveAppUsecase           *app.ApproveAppUsecase
	RejectRegistrationUsecase   *app.RejectRegistrationUsecase
	WithdrawApprovalUsecase     *app.WithdrawApprovalUsecase
}

// RegistrationsHandler serves the app approval (ADR-026 §8): the app starts and asks for the answer
// under /oauth2; an owner requests and an administrator decides under /api/v3.
type RegistrationsHandler struct {
	usecases      RegistrationsUsecases
	requireSignIn gin.HandlerFunc
	// verificationURI is the screen where people enter the user code (RFC 8628 §3.2).
	verificationURI string
}

func NewRegistrationsHandler(usecases RegistrationsUsecases, requireSignIn gin.HandlerFunc, verificationURI string) *RegistrationsHandler {
	return &RegistrationsHandler{usecases: usecases, requireSignIn: requireSignIn, verificationURI: verificationURI}
}

func (h *RegistrationsHandler) RegisterOAuth2(oauth2 *gin.RouterGroup) {
	oauth2.POST("/device_authorization", h.registerKey)
	oauth2.POST("/device_authorization/status", h.pollRegistration)
}

func (h *RegistrationsHandler) RegisterV3(v3 *gin.RouterGroup) {
	registrations := v3.Group("/app-registrations", h.requireSignIn)
	registrations.GET("", h.listApprovalRequests)
	registrations.GET("/:user_code", h.getRegistration)
	registrations.POST("/:user_code/request", h.requestApproval)
	registrations.POST("/:user_code/approve", h.approveApp)
	registrations.POST("/:user_code/reject", h.rejectRegistration)
	v3.DELETE("/apps/:id/approval", h.requireSignIn, h.withdrawApproval)
}

// clientForm reads the form the app sends (RFC 8628 §3.1); it answers and returns false if the
// form is not one.
func clientForm(c *gin.Context, names ...string) (map[string]string, bool) {
	if mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type")); err != nil || mediaType != "application/x-www-form-urlencoded" {
		errmap.WriteOAuthRequestError(c, "Send the parameters as application/x-www-form-urlencoded.")
		return nil, false
	}
	if err := c.Request.ParseForm(); err != nil {
		errmap.WriteOAuthRequestError(c, "The form could not be read.")
		return nil, false
	}
	values := map[string]string{}
	for _, name := range append([]string{"client_id", "client_assertion_type", "client_assertion"}, names...) {
		if len(c.Request.PostForm[name]) != 1 || c.Request.PostForm[name][0] == "" {
			errmap.WriteOAuthRequestError(c, "Send exactly one "+name+".")
			return nil, false
		}
		values[name] = c.Request.PostForm[name][0]
	}
	if values["client_assertion_type"] != clientAssertionType {
		errmap.WriteOAuthRequestError(c, "client_assertion_type must be "+clientAssertionType+".")
		return nil, false
	}
	return values, true
}

func (h *RegistrationsHandler) registerKey(c *gin.Context) {
	form, ok := clientForm(c)
	if !ok {
		return
	}
	from, _ := httpx.Origin(c)
	output, err := h.usecases.RegisterKeyUsecase.Run(c, app.RegisterKeyInput{
		ClientID: form["client_id"], Assertion: form["client_assertion"], From: from,
	})
	if err != nil {
		errmap.WriteOAuth(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"device_code":               output.DeviceCode,
		"user_code":                 output.UserCode.String(),
		"verification_uri":          h.verificationURI,
		"verification_uri_complete": h.verificationURI + "?user_code=" + output.UserCode.String(),
		"expires_in":                int(domain.RegistrationLifetime.Seconds()),
		"interval":                  int(domain.RegistrationInterval.Seconds()),
	})
}

func (h *RegistrationsHandler) pollRegistration(c *gin.Context) {
	form, ok := clientForm(c, "device_code")
	if !ok {
		return
	}
	err := h.usecases.PollRegistrationUsecase.Run(c, app.PollRegistrationInput{
		ClientID: form["client_id"], DeviceCode: form["device_code"], Assertion: form["client_assertion"],
	})
	if err != nil {
		errmap.WriteOAuth(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"client_id": form["client_id"]})
}

func (h *RegistrationsHandler) getRegistration(c *gin.Context) {
	output, err := h.usecases.GetRegistrationUsecase.Run(c, app.GetRegistrationInput{Actor: httpx.PrincipalOf(c), UserCode: c.Param("user_code")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, registrationBody(output.Registration, output.App))
}

func (h *RegistrationsHandler) listApprovalRequests(c *gin.Context) {
	output, err := h.usecases.ListApprovalRequestsUsecase.Run(c, app.ListApprovalRequestsInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Requests))
	for i, r := range output.Requests {
		items[i] = registrationBody(r.Registration, r.App)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *RegistrationsHandler) requestApproval(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.RequestApprovalInput{Actor: httpx.PrincipalOf(c), UserCode: c.Param("user_code"), RepositoryURL: body.String("repository_url", true)}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.RequestApprovalUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, registrationBody(output.Registration, output.App))
}

func (h *RegistrationsHandler) approveApp(c *gin.Context) {
	output, err := h.usecases.ApproveAppUsecase.Run(c, app.ApproveAppInput{Actor: httpx.PrincipalOf(c), UserCode: c.Param("user_code")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, registrationBody(output.Registration, output.App))
}

func (h *RegistrationsHandler) rejectRegistration(c *gin.Context) {
	output, err := h.usecases.RejectRegistrationUsecase.Run(c, app.RejectRegistrationInput{Actor: httpx.PrincipalOf(c), UserCode: c.Param("user_code")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, registrationBody(output.Registration, output.App))
}

func (h *RegistrationsHandler) withdrawApproval(c *gin.Context) {
	if err := h.usecases.WithdrawApprovalUsecase.Run(c, app.WithdrawApprovalInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id")}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// registrationBody shows an owner and an administrator what they decide on: the app with its owners
// and its approval, where the registration came from, the key and the source code (ADR-026 §8).
func registrationBody(r domain.Registration, a *domain.App) gin.H {
	body := gin.H{
		"user_code":      r.UserCode.String(),
		"app":            appBody(a),
		"from":           r.From,
		"key_thumbprint": r.Key.Thumbprint(),
		"status":         r.Status.String(),
		"started_at":     httpx.Timestamp(r.StartedAt),
		"expires_at":     httpx.Timestamp(r.ExpiresAt),
		"repository_url": nil,
		"requested_by":   nil,
		"requested_at":   nil,
		"decided_by":     nil,
		"decided_at":     nil,
	}
	if !r.RequestedBy.IsZero() {
		body["repository_url"] = r.Repository.String()
		body["requested_by"] = r.RequestedBy.Int64()
		body["requested_at"] = httpx.Timestamp(r.RequestedAt)
	}
	if !r.DecidedBy.IsZero() {
		body["decided_by"] = r.DecidedBy.Int64()
		body["decided_at"] = httpx.Timestamp(r.DecidedAt)
	}
	return body
}
