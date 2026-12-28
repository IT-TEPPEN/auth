package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ChangeAppUsecase: an owner or an administrator changes an app's name, description or URL
// (PATCH /api/v3/apps/{id}), based on the version they read. Input errors are answered before the
// permission.
type ChangeAppUsecase struct{ deps ChangeAppDeps }

type ChangeAppDeps struct {
	AppRepository domain.AppRepository
	// Schemes are what the server allows for the app's URL.
	Schemes domain.Schemes
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ChangeAppInput struct {
	Actor   principal.Principal
	AppID   string // from the path
	Version int64  // the version the change is based on
	// nil keeps the field as it is.
	Name        *string
	Description *string
	URL         *string // empty takes the URL away
}

type ChangeAppOutput struct {
	App *domain.App // after the change
}

func NewChangeAppUsecase(deps ChangeAppDeps) *ChangeAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ChangeAppUsecase{deps: deps}
}

func (u *ChangeAppUsecase) Run(ctx context.Context, in ChangeAppInput) (_ ChangeAppOutput, err error) {
	defer derrors.Wrap(&err, "client.ChangeAppUsecase.Run")
	change, err := validateAppChange(in.Name, in.Description, in.URL, u.deps.Schemes)
	if err != nil {
		return ChangeAppOutput{}, err
	}
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return ChangeAppOutput{}, domain.ErrAppNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ChangeAppOutput{}, err
	}
	var changed *domain.App
	err = u.deps.AppRepository.Update(ctx, id, func(_ context.Context, app *domain.App) error {
		if !isOwnerOrAdmin(in.Actor, app) {
			return audit.Deny(ErrNotAllowedChangeApp, actionUpdateApp, appTarget(id))
		}
		changed = app
		return app.Change(by, in.Version, change, u.deps.Now())
	})
	if err != nil {
		return ChangeAppOutput{}, err
	}
	return ChangeAppOutput{App: changed}, nil
}
