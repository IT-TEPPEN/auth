// Package handler serves the client context's endpoints.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type APIsUsecases struct {
	ListAPIsUsecase                   *app.ListAPIsUsecase
	GetAPIUsecase                     *app.GetAPIUsecase
	RegisterAPIUsecase                *app.RegisterAPIUsecase
	ChangeAPIUsecase                  *app.ChangeAPIUsecase
	ApproveTokenGrantReceiverUsecase  *app.ApproveTokenGrantReceiverUsecase
	WithdrawTokenGrantReceiverUsecase *app.WithdrawTokenGrantReceiverUsecase
}

// APIsHandler serves the APIs under /api/v3/apis (ADR-025 §6, ADR-026 §1).
type APIsHandler struct {
	usecases      APIsUsecases
	requireSignIn gin.HandlerFunc
	issuerURL     domain.IssuerURL
	// serveTokenGrants also shows whether an API is a receiver of them.
	serveTokenGrants bool
}

// issuerURL is ISSUER_URL, which the identifiers in the bodies are built from.
func NewAPIsHandler(usecases APIsUsecases, requireSignIn gin.HandlerFunc, issuerURL domain.IssuerURL, serveTokenGrants bool) *APIsHandler {
	return &APIsHandler{usecases: usecases, requireSignIn: requireSignIn, issuerURL: issuerURL, serveTokenGrants: serveTokenGrants}
}

func (h *APIsHandler) RegisterV3(v3 *gin.RouterGroup) {
	apis := v3.Group("/apis", h.requireSignIn)
	apis.GET("", h.listAPIs)
	apis.GET("/:id", h.getAPI)
	apis.POST("", h.registerAPI)
	apis.PATCH("/:id", h.changeAPI)
	if h.serveTokenGrants {
		apis.PUT("/:id/token-grant-receiver", h.approveTokenGrantReceiver)
		apis.DELETE("/:id/token-grant-receiver", h.withdrawTokenGrantReceiver)
	}
}

func (h *APIsHandler) approveTokenGrantReceiver(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ApproveTokenGrantReceiverInput{
		Actor: httpx.PrincipalOf(c), APIID: c.Param("id"), AuthorizationDetailsTypes: body.Strings("authorization_details_types"),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ApproveTokenGrantReceiverUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, h.apiBody(output.API))
}

func (h *APIsHandler) withdrawTokenGrantReceiver(c *gin.Context) {
	err := h.usecases.WithdrawTokenGrantReceiverUsecase.Run(c, app.WithdrawTokenGrantReceiverInput{Actor: httpx.PrincipalOf(c), APIID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *APIsHandler) listAPIs(c *gin.Context) {
	output, err := h.usecases.ListAPIsUsecase.Run(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.APIs))
	for i, api := range output.APIs {
		items[i] = h.apiBody(api)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *APIsHandler) getAPI(c *gin.Context) {
	output, err := h.usecases.GetAPIUsecase.Run(c, app.GetAPIInput{APIID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, h.apiBody(output.API))
}

func (h *APIsHandler) registerAPI(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.RegisterAPIInput{
		Actor:       httpx.PrincipalOf(c),
		AppID:       body.String("app_id", true),
		Name:        body.String("name", true),
		Description: body.String("description", false),
	}
	for _, scope := range body.Objects("scopes") {
		in.Scopes = append(in.Scopes, app.ScopeInput{Name: scope.String("name", true), Description: scope.String("description", false), GrantPolicy: scope.String("grant_policy", false)})
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.RegisterAPIUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Location", httpx.V3Prefix+"/apis/"+output.API.ID().String())
	c.JSON(http.StatusCreated, h.apiBody(output.API))
}

// changeAPI changes only the fields sent; scopes replace all the scopes.
func (h *APIsHandler) changeAPI(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeAPIInput{Actor: httpx.PrincipalOf(c), APIID: c.Param("id"), Version: body.Int("version", true)}
	optional := func(name string) *string {
		if !body.Has(name) {
			return nil
		}
		s := body.String(name, true)
		return &s
	}
	in.Identifier = optional("identifier")
	in.Name = optional("name")
	in.Description = optional("description")
	if body.Has("scopes") {
		var scopes []app.ScopeInput
		for _, scope := range body.Objects("scopes") {
			scopes = append(scopes, app.ScopeInput{Name: scope.String("name", true), Description: scope.String("description", false), GrantPolicy: scope.String("grant_policy", false)})
		}
		in.Scopes = &scopes
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeAPIUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, h.apiBody(output.API))
}

func (h *APIsHandler) apiBody(api *domain.API) gin.H {
	scopes := make([]gin.H, 0)
	for _, scope := range api.Scopes() {
		scopes = append(scopes, gin.H{
			"name": scope.Name().String(), "description": scope.Description().String(),
			"grant_policy": scope.GrantPolicy().String(),
		})
	}
	var appID any // null for the auth app's own API
	if !api.IsSelf() {
		appID = api.App().String()
	}
	body := gin.H{
		"id":          api.ID().String(),
		"app_id":      appID,
		"identifier":  api.Identifier(h.issuerURL).String(),
		"name":        api.Name().String(),
		"description": api.Description().String(),
		"scopes":      scopes,
		// built_in: the auth app's own API, kept by the server; no one changes it.
		"built_in":   api.IsSelf(),
		"version":    api.Version(),
		"created_at": httpx.Timestamp(api.CreatedAt()),
		"updated_at": httpx.Timestamp(api.UpdatedAt()),
	}
	if h.serveTokenGrants && !api.IsSelf() {
		body["token_grant_receiver"] = tokenGrantReceiverBody(api.TokenGrantReceiver())
	}
	return body
}

// tokenGrantReceiverBody is null for an API not approved.
func tokenGrantReceiverBody(receiver *domain.TokenGrantReceiver) any {
	if receiver == nil {
		return nil
	}
	return gin.H{
		"authorization_details_types": domain.AuthorizationDetailsTypeStrings(receiver.Types),
		"approved_by":                 receiver.ApprovedBy.Int64(),
		"approved_at":                 httpx.Timestamp(receiver.ApprovedAt),
	}
}
