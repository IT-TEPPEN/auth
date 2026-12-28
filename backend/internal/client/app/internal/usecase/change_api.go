package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ChangeAPIUsecase: an owner of the app, or an administrator, changes its API's name, description
// or scopes (PATCH /api/v3/apis/{id}, ADR-026 §1), based on the version they read. Input errors are
// answered before the permission, as in RegisterAPIUsecase. No one changes the auth app's own API.
type ChangeAPIUsecase struct{ deps ChangeAPIDeps }

type ChangeAPIDeps struct {
	APIRepository domain.APIRepository
	AppRepository domain.AppRepository
	// IssuerURL is ISSUER_URL, which the identifier sent back is checked against.
	IssuerURL domain.IssuerURL
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ChangeAPIInput struct {
	Actor   principal.Principal
	APIID   string // from the path
	Version int64  // the version the change is based on
	// Identifier is the identifier sent back, if any; it must be the current one.
	Identifier *string
	// nil keeps the field as it is; Scopes replace all the scopes.
	Name        *string
	Description *string
	Scopes      *[]ScopeInput
}

type ChangeAPIOutput struct {
	API *domain.API // after the change
}

func NewChangeAPIUsecase(deps ChangeAPIDeps) *ChangeAPIUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ChangeAPIUsecase{deps: deps}
}

func (u *ChangeAPIUsecase) Run(ctx context.Context, in ChangeAPIInput) (_ ChangeAPIOutput, err error) {
	defer derrors.Wrap(&err, "client.ChangeAPIUsecase.Run")
	change, err := validateAPIChange(in.Name, in.Description, in.Scopes)
	if err != nil {
		return ChangeAPIOutput{}, err
	}
	id, err := domain.NewAPIID(in.APIID)
	if err != nil {
		return ChangeAPIOutput{}, domain.ErrAPINotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ChangeAPIOutput{}, err
	}
	var changed *domain.API
	err = u.deps.APIRepository.Update(ctx, id, func(ctx context.Context, api *domain.API) error {
		if !api.IsSelf() {
			app, err := u.deps.AppRepository.Find(ctx, api.App())
			if err != nil {
				return err
			}
			if app == nil || !isOwnerOrAdmin(in.Actor, app) {
				return audit.Deny(ErrNotAllowedChangeAPI, actionUpdateAPI, apiTarget(id))
			}
		}
		changed = api
		return api.Change(by, in.Version, in.Identifier, u.deps.IssuerURL, change, u.deps.Now())
	})
	if err != nil {
		return ChangeAPIOutput{}, err
	}
	return ChangeAPIOutput{API: changed}, nil
}
