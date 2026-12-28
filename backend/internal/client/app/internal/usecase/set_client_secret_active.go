package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// SetClientSecretActiveUsecase: an owner of an app, or an administrator, turns one of its
// client_secrets off, or back on (PATCH /api/v3/apps/{id}/sso/client-secrets/{secret_id}).
type SetClientSecretActiveUsecase struct{ deps SetClientSecretActiveDeps }

type SetClientSecretActiveDeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	AppRepository         domain.AppRepository
}

type SetClientSecretActiveInput struct {
	Actor          principal.Principal
	AppID          string // from the path
	ClientSecretID string // from the path
	Active         bool
}

type SetClientSecretActiveOutput struct {
	ClientSecret *domain.ClientSecret // after the change
}

func NewSetClientSecretActiveUsecase(deps SetClientSecretActiveDeps) *SetClientSecretActiveUsecase {
	return &SetClientSecretActiveUsecase{deps: deps}
}

func (u *SetClientSecretActiveUsecase) Run(ctx context.Context, in SetClientSecretActiveInput) (_ SetClientSecretActiveOutput, err error) {
	defer derrors.Wrap(&err, "client.SetClientSecretActiveUsecase.Run")
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return SetClientSecretActiveOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return SetClientSecretActiveOutput{}, err
	}
	if app == nil {
		return SetClientSecretActiveOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		action := actionDisableClientSecret
		if in.Active {
			action = actionEnableClientSecret
		}
		return SetClientSecretActiveOutput{}, audit.Deny(ErrNotAllowedChangeSSO, action, appTarget(appID))
	}
	id, err := domain.NewClientSecretID(in.ClientSecretID)
	if err != nil {
		return SetClientSecretActiveOutput{}, domain.ErrClientSecretNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return SetClientSecretActiveOutput{}, err
	}
	var changed *domain.ClientSecret
	err = u.deps.SSOSettingsRepository.Update(ctx, appID, func(_ context.Context, settings *domain.SSOSettings) error {
		changed, err = settings.SetClientSecretActive(by, id, in.Active)
		return err
	})
	if err != nil {
		return SetClientSecretActiveOutput{}, err
	}
	return SetClientSecretActiveOutput{ClientSecret: changed}, nil
}
