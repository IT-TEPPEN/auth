package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type SSOSettingsUsecases struct {
	CreateSSOUsecase *app.CreateSSOUsecase
	GetSSOUsecase    *app.GetSSOUsecase
	ChangeSSOUsecase *app.ChangeSSOUsecase

	IssueClientSecretUsecase     *app.IssueClientSecretUsecase
	SetClientSecretActiveUsecase *app.SetClientSecretActiveUsecase
	RemoveClientSecretUsecase    *app.RemoveClientSecretUsecase
}

// SSOSettingsHandler serves an app's SSO settings under /api/v3/apps/{id}/sso (ADR-010 §1.1).
type SSOSettingsHandler struct {
	usecases      SSOSettingsUsecases
	requireSignIn gin.HandlerFunc
}

func NewSSOSettingsHandler(usecases SSOSettingsUsecases, requireSignIn gin.HandlerFunc) *SSOSettingsHandler {
	return &SSOSettingsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *SSOSettingsHandler) RegisterV3(v3 *gin.RouterGroup) {
	sso := v3.Group("/apps/:id/sso", h.requireSignIn)
	sso.GET("", h.getSSOSettings)
	sso.POST("", h.createSSOSettings)
	sso.PATCH("", h.changeSSOSettings)
	sso.POST("/client-secrets", h.issueClientSecret)
	sso.PATCH("/client-secrets/:secret_id", h.setClientSecretActive)
	sso.DELETE("/client-secrets/:secret_id", h.removeClientSecret)
}

func (h *SSOSettingsHandler) getSSOSettings(c *gin.Context) {
	output, err := h.usecases.GetSSOUsecase.Run(c, app.GetSSOInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, ssoSettingsBody(output.SSOSettings))
}

func (h *SSOSettingsHandler) createSSOSettings(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := domain.SSOInput{
		ClientType:             body.String("client_type", true),
		RedirectURIs:           body.Strings("redirect_uris"),
		PostLogoutRedirectURIs: body.Strings("post_logout_redirect_uris"),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.CreateSSOUsecase.Run(c, app.CreateSSOInput{
		Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), SSO: in,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Location", httpx.V3Prefix+"/apps/"+output.SSOSettings.ID().String()+"/sso")
	c.JSON(http.StatusCreated, ssoSettingsBody(output.SSOSettings))
}

// changeSSOSettings changes only the fields sent; a list replaces the whole list.
func (h *SSOSettingsHandler) changeSSOSettings(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeSSOInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), Version: body.Int("version", true)}
	if body.Has("client_type") {
		t := body.String("client_type", true)
		in.Change.ClientType = &t
	}
	list := func(name string) *[]string {
		if !body.Has(name) {
			return nil
		}
		uris := body.Strings(name)
		return &uris
	}
	in.Change.RedirectURIs = list("redirect_uris")
	in.Change.PostLogoutRedirectURIs = list("post_logout_redirect_uris")
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeSSOUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, ssoSettingsBody(output.SSOSettings))
}

// issueClientSecret answers the value once; the answer must not be cached anywhere.
func (h *SSOSettingsHandler) issueClientSecret(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := domain.ClientSecretInput{Name: body.String("name", true), ExpiresInDays: body.Int("expires_in_days", true)}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.IssueClientSecretUsecase.Run(c, app.IssueClientSecretInput{
		Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), ClientSecret: in,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	answer := clientSecretBody(output.ClientSecret)
	answer["value"] = output.Value
	c.JSON(http.StatusCreated, answer)
}

func (h *SSOSettingsHandler) setClientSecretActive(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	active := body.Bool("active", true)
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.SetClientSecretActiveUsecase.Run(c, app.SetClientSecretActiveInput{
		Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), ClientSecretID: c.Param("secret_id"), Active: active,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, clientSecretBody(output.ClientSecret))
}

func (h *SSOSettingsHandler) removeClientSecret(c *gin.Context) {
	err := h.usecases.RemoveClientSecretUsecase.Run(c, app.RemoveClientSecretInput{
		Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), ClientSecretID: c.Param("secret_id"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// clientSecretBody never holds the value or its hash.
func clientSecretBody(s *domain.ClientSecret) gin.H {
	return gin.H{
		"id":         s.ID().String(),
		"name":       s.Name().String(),
		"active":     s.IsActive(),
		"created_by": s.CreatedBy().Int64(),
		"created_at": httpx.Timestamp(s.CreatedAt()),
		"expires_at": httpx.Timestamp(s.ExpiresAt()),
	}
}

func ssoSettingsBody(s *domain.SSOSettings) gin.H {
	secrets := make([]gin.H, 0)
	for _, secret := range s.ClientSecrets() {
		secrets = append(secrets, clientSecretBody(secret))
	}
	return gin.H{
		// client_id: the app's ID, which apps send to /oauth2/authorize.
		"client_id":                 s.ID().String(),
		"client_type":               s.ClientType().String(),
		"redirect_uris":             domain.RedirectURIStrings(s.RedirectURIs()),
		"post_logout_redirect_uris": domain.RedirectURIStrings(s.PostLogoutRedirectURIs()),
		"client_secrets":            secrets,
		"version":                   s.Version(),
		"created_at":                httpx.Timestamp(s.CreatedAt()),
		"updated_at":                httpx.Timestamp(s.UpdatedAt()),
	}
}
