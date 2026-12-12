package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

// registerTokens serves /api/tokens: tokens for other applications and their refresh sessions.
func (h *Handler) registerTokens(api *gin.RouterGroup) {
	api.POST("/tokens", h.RequireSignIn(), h.issueForApplication)
	api.POST("/tokens/refresh", h.refreshForApplication)
	api.GET("/tokens", h.RequireSignIn(), h.listAllSessions)
	api.GET("/tokens/my", h.RequireSignIn(), h.listMySessions)
	api.DELETE("/tokens/my/key/:key_id", h.RequireSignIn(), h.removeMySession)
}

// bearer answers 403 like FastAPI's HTTPBearer: "Not authenticated" without credentials,
// "Invalid authentication credentials" for another scheme.
func bearer(c *gin.Context) (string, bool) {
	scheme, credentials, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if scheme == "" || credentials == "" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"detail": "Not authenticated"})
		return "", false
	}
	if !strings.EqualFold(scheme, "Bearer") {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"detail": "Invalid authentication credentials"})
		return "", false
	}
	return credentials, true
}

func bindUsecase(c *gin.Context) (string, bool) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "usecase", Required: true})
	if !ok {
		return "", false
	}
	return httpx.Value(body, "usecase"), true
}

func (h *Handler) issueForApplication(c *gin.Context) {
	usecase, ok := bindUsecase(c)
	if !ok {
		return
	}
	output, err := h.usecases.IssueApplicationTokensUsecase.Run(c, app.IssueApplicationTokensInput{
		AccountID: httpx.PrincipalOf(c).AccountID(), Audience: usecase,
	})
	h.writeTokens(c, output.Tokens, err)
}

func (h *Handler) refreshForApplication(c *gin.Context) {
	raw, ok := bearer(c)
	if !ok {
		return
	}
	usecase, ok := bindUsecase(c)
	if !ok {
		return
	}
	output, err := h.usecases.RefreshApplicationTokensUsecase.Run(c, app.RefreshApplicationTokensInput{
		RefreshToken: raw, Audience: usecase,
	})
	h.writeTokens(c, output.Tokens, err)
}

// writeTokens answers TokenSchema.ReadToken of the Python version.
func (h *Handler) writeTokens(c *gin.Context, tokens *app.Tokens, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": tokens.AccessToken, "refresh_token": tokens.RefreshToken})
}

func (h *Handler) listAllSessions(c *gin.Context) { h.listSessions(c, true) }

func (h *Handler) listMySessions(c *gin.Context) { h.listSessions(c, false) }

func (h *Handler) listSessions(c *gin.Context, everyone bool) {
	output, err := h.usecases.ListApplicationSessionsUsecase.Run(c, app.ListApplicationSessionsInput{
		Actor: httpx.PrincipalOf(c), Everyone: everyone,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := make([]gin.H, 0, len(output.Sessions))
	for _, v := range output.Sessions {
		out = append(out, sessionResponse(v))
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) removeMySession(c *gin.Context) {
	if err := h.usecases.RemoveMySessionUsecase.Run(c, app.RemoveMySessionInput{Actor: httpx.PrincipalOf(c), Key: c.Param("key_id")}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// sessionResponse matches TokenSchema.ReadSession of the Python version.
// exp is a column the Python version never filled, so it is always null.
func sessionResponse(v app.SessionView) gin.H {
	res := gin.H{
		"id": v.ID, "user_id": v.AccountID.Int64(), "key": v.Key, "usecase": v.Audience,
		"token_exp": httpx.Timestamp(v.ExpiresAt), "exp": nil,
		"updated_at": httpx.Timestamp(v.UpdatedAt),
		"email":      nil, "employee_num": nil, "name": nil, "last_name": nil, "first_name": nil, "phs_number": nil,
		"organization_id": nil, "organization_name": nil,
	}
	o := v.Owner
	if o == nil {
		return res
	}
	res["email"] = o.Email
	if p := o.Profile; p != nil {
		res["employee_num"], res["last_name"], res["first_name"], res["phs_number"] = p.EmployeeNum, p.LastName, p.FirstName, p.PhsNumber
		res["name"] = p.LastName + " " + p.FirstName
	}
	if org := o.Organization; org != nil {
		res["organization_id"], res["organization_name"] = org.ID, org.Name
	}
	return res
}
