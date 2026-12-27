package handler

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// clientAssertionType is the only client authentication the endpoints accept (RFC 7523 §2.2).
const clientAssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

type ApprovalsUsecases struct {
	GetKeyStatusUsecase         *app.GetKeyStatusUsecase
	RequestApprovalUsecase      *app.RequestApprovalUsecase
	ListApprovalRequestsUsecase *app.ListApprovalRequestsUsecase
	ApproveAppUsecase           *app.ApproveAppUsecase
	RejectApprovalUsecase       *app.RejectApprovalUsecase
	WithdrawApprovalUsecase     *app.WithdrawApprovalUsecase
}

// ApprovalsHandler serves the app approval (ADR-026 §8): an owner requests and an administrator
// decides under /api/v3, and the app asks about its key under /oauth2.
type ApprovalsHandler struct {
	usecases      ApprovalsUsecases
	requireSignIn gin.HandlerFunc
}

func NewApprovalsHandler(usecases ApprovalsUsecases, requireSignIn gin.HandlerFunc) *ApprovalsHandler {
	return &ApprovalsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *ApprovalsHandler) RegisterOAuth2(oauth2 *gin.RouterGroup) {
	oauth2.POST("/key-status", h.getKeyStatus)
}

func (h *ApprovalsHandler) RegisterV3(v3 *gin.RouterGroup) {
	v3.GET("/approval-requests", h.requireSignIn, h.listApprovalRequests)
	requests := v3.Group("/apps/:id/approval-requests", h.requireSignIn)
	requests.POST("", h.requestApproval)
	requests.POST("/:request_id/approve", h.approveApp)
	requests.POST("/:request_id/reject", h.rejectApproval)
	v3.DELETE("/apps/:id/approval", h.requireSignIn, h.withdrawApproval)
}

// clientForm reads the form the app sends (RFC 7523 §2.2); it answers and returns false if the
// form is not one.
func clientForm(c *gin.Context) (map[string]string, bool) {
	if mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type")); err != nil || mediaType != "application/x-www-form-urlencoded" {
		errmap.WriteOAuthRequestError(c, "Send the parameters as application/x-www-form-urlencoded.")
		return nil, false
	}
	if err := c.Request.ParseForm(); err != nil {
		errmap.WriteOAuthRequestError(c, "The form could not be read.")
		return nil, false
	}
	values := map[string]string{}
	for _, name := range []string{"client_id", "client_assertion_type", "client_assertion"} {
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

func (h *ApprovalsHandler) getKeyStatus(c *gin.Context) {
	form, ok := clientForm(c)
	if !ok {
		return
	}
	output, err := h.usecases.GetKeyStatusUsecase.Run(c, app.GetKeyStatusInput{ClientID: form["client_id"], Assertion: form["client_assertion"]})
	if err != nil {
		errmap.WriteOAuth(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"status": output.Status.String()})
}

func (h *ApprovalsHandler) listApprovalRequests(c *gin.Context) {
	output, err := h.usecases.ListApprovalRequestsUsecase.Run(c, app.ListApprovalRequestsInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Apps))
	for i, a := range output.Apps {
		items[i] = appBody(a)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ApprovalsHandler) requestApproval(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.RequestApprovalInput{
		Actor: httpx.PrincipalOf(c), AppID: c.Param("id"),
		RepositoryURL: body.String("repository_url", true), PublicKey: body.String("public_key", false),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.RequestApprovalUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func (h *ApprovalsHandler) approveApp(c *gin.Context) {
	output, err := h.usecases.ApproveAppUsecase.Run(c, app.ApproveAppInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), RequestID: c.Param("request_id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func (h *ApprovalsHandler) rejectApproval(c *gin.Context) {
	output, err := h.usecases.RejectApprovalUsecase.Run(c, app.RejectApprovalInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), RequestID: c.Param("request_id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func (h *ApprovalsHandler) withdrawApproval(c *gin.Context) {
	if err := h.usecases.WithdrawApprovalUsecase.Run(c, app.WithdrawApprovalInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id")}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
