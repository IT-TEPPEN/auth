package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type GrantsUsecases struct {
	ListGrantsOfAppUsecase *app.ListGrantsOfAppUsecase
	ListGrantsOfAPIUsecase *app.ListGrantsOfAPIUsecase
	RequestGrantUsecase    *app.RequestGrantUsecase
	ApproveGrantUsecase    *app.ApproveGrantUsecase
	RejectGrantUsecase     *app.RejectGrantUsecase
	RevokeGrantUsecase     *app.RevokeGrantUsecase
}

// GrantsHandler serves the grants of API scopes to apps (ADR-026 §3).
type GrantsHandler struct {
	usecases      GrantsUsecases
	requireSignIn gin.HandlerFunc
}

func NewGrantsHandler(usecases GrantsUsecases, requireSignIn gin.HandlerFunc) *GrantsHandler {
	return &GrantsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *GrantsHandler) RegisterV3(v3 *gin.RouterGroup) {
	v3.GET("/apps/:id/grants", h.requireSignIn, h.listGrantsOfApp)
	v3.POST("/apps/:id/grants", h.requireSignIn, h.requestGrant)
	v3.GET("/apis/:id/grants", h.requireSignIn, h.listGrantsOfAPI)
	grants := v3.Group("/grants", h.requireSignIn)
	grants.POST("/:id/approve", h.approveGrant)
	grants.POST("/:id/reject", h.rejectGrant)
	grants.DELETE("/:id", h.revokeGrant)
}

func (h *GrantsHandler) listGrantsOfApp(c *gin.Context) {
	output, err := h.usecases.ListGrantsOfAppUsecase.Run(c, app.ListGrantsOfAppInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Grants))
	for i, g := range output.Grants {
		items[i] = grantBody(g, output.App)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *GrantsHandler) listGrantsOfAPI(c *gin.Context) {
	output, err := h.usecases.ListGrantsOfAPIUsecase.Run(c, app.ListGrantsOfAPIInput{Actor: httpx.PrincipalOf(c), APIID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Grants))
	for i, g := range output.Grants {
		items[i] = grantBody(g, output.Apps[g.App()])
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// requestGrant answers 201 for a new grant and 200 for one the app had already.
func (h *GrantsHandler) requestGrant(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := domain.GrantInput{
		APIID: body.String("api_id", true),
		Scope: body.String("scope", true),
		Mode:  body.String("mode", true),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.RequestGrantUsecase.Run(c, app.RequestGrantInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), Grant: in})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	status := http.StatusOK
	if output.Created {
		status = http.StatusCreated
	}
	c.JSON(status, grantBody(output.Grant, output.App))
}

func (h *GrantsHandler) approveGrant(c *gin.Context) {
	output, err := h.usecases.ApproveGrantUsecase.Run(c, app.ApproveGrantInput{Actor: httpx.PrincipalOf(c), GrantID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, grantBody(output.Grant, output.App))
}

func (h *GrantsHandler) rejectGrant(c *gin.Context) {
	output, err := h.usecases.RejectGrantUsecase.Run(c, app.RejectGrantInput{Actor: httpx.PrincipalOf(c), GrantID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, grantBody(output.Grant, output.App))
}

func (h *GrantsHandler) revokeGrant(c *gin.Context) {
	if err := h.usecases.RevokeGrantUsecase.Run(c, app.RevokeGrantInput{Actor: httpx.PrincipalOf(c), GrantID: c.Param("id")}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// grantBody takes the app that uses the scope, so the API's owners can tell who asked, and whether
// the grant is in effect.
func grantBody(g *domain.Grant, a *domain.App) gin.H {
	body := gin.H{
		"id":           g.ID().String(),
		"app":          gin.H{"id": a.ID().String(), "name": a.Name().String()},
		"api_id":       g.API().String(),
		"scope":        g.Scope().String(),
		"mode":         g.Mode().String(),
		"status":       g.Status().String(),
		"requested_by": g.RequestedBy().Int64(), // account ID
		"requested_at": httpx.Timestamp(g.RequestedAt()),
		"decided_by":   nil,
		"decided_at":   nil,
		// The policy that approved the grant without anyone (ADR-026 §4).
		"approved_by_policy": nil,
		"in_effect":          g.InEffect(a),
	}
	if !g.ApprovedBy().IsZero() {
		body["approved_by_policy"] = g.ApprovedBy().String()
	}
	if !g.DecidedBy().IsZero() { // nobody decides on a grant approved by the policy
		body["decided_by"] = g.DecidedBy().Int64()
	}
	if !g.DecidedAt().IsZero() {
		body["decided_at"] = httpx.Timestamp(g.DecidedAt())
	}
	return body
}
