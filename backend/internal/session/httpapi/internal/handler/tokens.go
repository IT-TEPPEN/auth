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

func actor(c *gin.Context) app.Actor {
	p := httpx.PrincipalOf(c)
	return app.Actor{AccountID: p.AccountID, IsAdmin: p.IsAdmin}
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
	tokens, err := h.svc.IssueForApplication(c, actor(c).AccountID, usecase)
	h.writeTokens(c, tokens, err)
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
	tokens, err := h.svc.RefreshForApplication(c, raw, usecase)
	h.writeTokens(c, tokens, err)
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
	views, err := h.svc.Sessions(c, actor(c), everyone)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := make([]gin.H, 0, len(views))
	for _, v := range views {
		out = append(out, sessionResponse(v))
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) removeMySession(c *gin.Context) {
	if err := h.svc.RemoveMySession(c, actor(c), c.Param("key_id")); err != nil {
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
