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
	// Create and Update store the API's events with it, in the audit log. They return
	// model.ErrDuplicateIdentifier if another API has the identifier; Create returns
	// model.ErrDuplicateAPIID if another API has the ID, and model.ErrAppHasAPI if the app has one.
	Create(ctx context.Context, api *model.API) error
	// Update saves what change did, or nothing if change returns an error (Update returns it). It
	// returns model.ErrAPINotFound without calling change if the API does not exist. Updates of one
	// API run one after another.
	Update(ctx context.Context, id value.APIID, change func(*model.API) error) error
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
	// Create and Update store the app's events with it, in the audit log. Create returns
	// model.ErrDuplicateAppID if another app has the ID.
	Create(ctx context.Context, app *model.App) error
	// Update saves what change did, or nothing if change returns an error (Update returns it). It
	// returns model.ErrAppNotFound without calling change if the app does not exist. Updates of one
	// app run one after another.
	Update(ctx context.Context, id value.AppID, change func(*model.App) error) error
}
