package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// IssueClientSecretUsecase: an owner of a confidential app, or an administrator, issues a
// client_secret (POST /api/v3/apps/{id}/sso/client-secrets). The value is returned only now; only
// its hash is stored. Input errors are answered before the permission, like the other use cases.
type IssueClientSecretUsecase struct{ deps IssueClientSecretDeps }

type IssueClientSecretDeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	AppRepository         domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type IssueClientSecretInput struct {
	Actor         principal.Principal
	AppID         string // from the path
	Name          string
	ExpiresInDays int64
}

type IssueClientSecretOutput struct {
	ClientSecret *domain.ClientSecret
	Value        string // the client_secret itself, shown only now
}

func NewIssueClientSecretUsecase(deps IssueClientSecretDeps) *IssueClientSecretUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &IssueClientSecretUsecase{deps: deps}
}

func (u *IssueClientSecretUsecase) Run(ctx context.Context, in IssueClientSecretInput) (_ IssueClientSecretOutput, err error) {
	defer derrors.Wrap(&err, "client.IssueClientSecretUsecase.Run")
	name, lifetime, err := domain.ValidateClientSecret(in.Name, in.ExpiresInDays)
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return IssueClientSecretOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	if app == nil {
		return IssueClientSecretOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return IssueClientSecretOutput{}, audit.Deny(ErrNotAllowedChangeSSO, actionIssueClientSecret, appTarget(appID))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	random, err := secret.RandomString(domain.ClientSecretRandomLength)
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	value := domain.ClientSecretPrefix + random
	hash, err := domain.NewClientSecretHash(secret.Hash(value))
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	id, err := u.deps.SSOSettingsRepository.NextClientSecretID(ctx)
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	var issued *domain.ClientSecret
	err = u.deps.SSOSettingsRepository.Update(ctx, appID, func(_ context.Context, settings *domain.SSOSettings) error {
		issued, err = settings.IssueClientSecret(by, id, name, lifetime, hash, u.deps.Now())
		return err
	})
	if err != nil {
		return IssueClientSecretOutput{}, err
	}
	return IssueClientSecretOutput{ClientSecret: issued, Value: value}, nil
}
