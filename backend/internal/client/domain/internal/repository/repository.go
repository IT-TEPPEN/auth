// Package repository defines the client context's repositories (implemented in client/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

type APIRepository interface {
	// NextID makes an ID for a new API.
	NextID(ctx context.Context) (value.APIID, error)
	// List returns every API, oldest first.
	List(ctx context.Context) ([]*model.API, error)
	// Find returns nil if the API does not exist.
	Find(ctx context.Context, id value.APIID) (*model.API, error)
	// FindByApp returns nil if the app has no API.
	FindByApp(ctx context.Context, app value.AppID) (*model.API, error)
	// Create and Update store the API's events with it, in the audit log. They return
	// model.ErrDuplicateIdentifier if another API has the identifier; Create returns
	// model.ErrDuplicateAPIID if another API has the ID, and model.ErrAppHasAPI if the app has one.
	Create(ctx context.Context, api *model.API) error
	// Update saves what change did, or nothing if change returns an error (Update returns it). It
	// returns model.ErrAPINotFound without calling change if the API does not exist. Updates of one
	// API run one after another.
	Update(ctx context.Context, id value.APIID, change func(context.Context, *model.API) error) error
}

type AppRepository interface {
	// NextID makes an ID for a new app.
	NextID(ctx context.Context) (value.AppID, error)
	// List returns every app, oldest first.
	List(ctx context.Context) ([]*model.App, error)
	// ListOwnedBy returns the apps the account owns, oldest first.
	ListOwnedBy(ctx context.Context, account value.AccountID) ([]*model.App, error)
	// Find returns nil if the app does not exist.
	Find(ctx context.Context, id value.AppID) (*model.App, error)
	// NextApprovalRequestID makes an ID for a new request.
	NextApprovalRequestID(ctx context.Context) (value.ApprovalRequestID, error)
	// ListRequestingApproval returns the apps with a request, rejected and expired ones included.
	ListRequestingApproval(ctx context.Context) ([]*model.App, error)
	// Create and Update store the app's events with it, in the audit log. Create returns
	// model.ErrDuplicateAppID if another app has the ID; Update returns
	// model.ErrDuplicateApprovalRequestID if another app's request has the ID.
	Create(ctx context.Context, app *model.App) error
	// Update saves what change did, or nothing if change returns an error (Update returns it). It
	// returns model.ErrAppNotFound without calling change if the app does not exist. Updates of one
	// app run one after another.
	Update(ctx context.Context, id value.AppID, change func(context.Context, *model.App) error) error
}

type GrantRepository interface {
	// NextID makes an ID for a new grant.
	NextID(ctx context.Context) (value.GrantID, error)
	// Find returns nil if the grant does not exist.
	Find(ctx context.Context, id value.GrantID) (*model.Grant, error)
	// FindFor returns the app's grant of the scope for the mode, or nil.
	FindFor(ctx context.Context, app value.AppID, api value.APIID, scope value.ScopeName, mode value.GrantMode) (*model.Grant, error)
	// ListByApp returns the grants the app asked for; ListByAPI those of the API's scopes. Oldest
	// request first.
	ListByApp(ctx context.Context, app value.AppID) ([]*model.Grant, error)
	ListByAPI(ctx context.Context, api value.APIID) ([]*model.Grant, error)
	// Create and Update store the grant's events with it, in the audit log. Create returns
	// model.ErrDuplicateGrant if the app has a grant of the scope for the mode,
	// model.ErrDuplicateGrantID if another grant has the ID, and model.ErrNoSuchScope if the API
	// no longer has the scope.
	Create(ctx context.Context, grant *model.Grant) error
	// Update saves what change did, removing a revoked grant, or nothing if change returns an error
	// (Update returns it). It returns model.ErrGrantNotFound without calling change if the grant
	// does not exist. Updates of one grant run one after another.
	Update(ctx context.Context, id value.GrantID, change func(context.Context, *model.Grant) error) error
}

type SSOSettingsRepository interface {
	// NextClientSecretID makes an ID for a new client_secret.
	NextClientSecretID(ctx context.Context) (value.ClientSecretID, error)
	// Find returns nil if the app has no SSO settings.
	Find(ctx context.Context, app value.AppID) (*model.SSOSettings, error)
	// Create and Update store the settings and their client_secrets, and their events in the audit
	// log. Create returns
	// model.ErrAppHasSSO if the app has settings.
	Create(ctx context.Context, settings *model.SSOSettings) error
	// Update saves what change did, or nothing if change returns an error (Update returns it). It
	// returns model.ErrSSONotFound without calling change if the app has no settings. Updates of one
	// app's settings run one after another.
	Update(ctx context.Context, app value.AppID, change func(context.Context, *model.SSOSettings) error) error
}

type ConsentRepository interface {
	// Find returns the person's consent to the app; model.NoConsent if they have allowed it nothing.
	Find(ctx context.Context, id value.ConsentID) (*model.Consent, error)
	// ListByAccount returns the person's consents, by app ID.
	ListByAccount(ctx context.Context, account value.AccountID) ([]*model.Consent, error)
	// Update saves what change did to the person's consent, and its events in the audit log.
	// Updates of one consent run one after another.
	Update(ctx context.Context, id value.ConsentID, change func(*model.Consent)) error
}
