package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RemoveClientSecretUsecase: an owner of an app, or an administrator, removes one of its
// client_secrets (DELETE /api/v3/apps/{id}/sso/client-secrets/{secret_id}).
type RemoveClientSecretUsecase struct{ deps RemoveClientSecretDeps }

type RemoveClientSecretDeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	AppRepository         domain.AppRepository
}

type RemoveClientSecretInput struct {
	Actor          principal.Principal
	AppID          string // from the path
	ClientSecretID string // from the path
}

func NewRemoveClientSecretUsecase(deps RemoveClientSecretDeps) *RemoveClientSecretUsecase {
	return &RemoveClientSecretUsecase{deps: deps}
}

func (u *RemoveClientSecretUsecase) Run(ctx context.Context, in RemoveClientSecretInput) (err error) {
	defer derrors.Wrap(&err, "client.RemoveClientSecretUsecase.Run")
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return audit.Deny(ErrNotAllowedChangeSSO, actionRemoveClientSecret, appTarget(appID))
	}
	id, err := domain.NewClientSecretID(in.ClientSecretID)
	if err != nil {
		return domain.ErrClientSecretNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.SSOSettingsRepository.Update(ctx, appID, func(_ context.Context, settings *domain.SSOSettings) error {
		return settings.RemoveClientSecret(by, id)
	})
}
