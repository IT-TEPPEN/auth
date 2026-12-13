package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// IssueAccessKeyUsecase: an admin or a manager issues an access key for a system user that is not
// deleted (POST /api/v2/system-users/{id}/access-keys). The key's value is returned only now; only its
// hash is stored.
type IssueAccessKeyUsecase struct{ deps IssueAccessKeyDeps }

type IssueAccessKeyDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

// IssueAccessKeyInput: pointers are fields that may be missing from the request.
type IssueAccessKeyInput struct {
	Actor         principal.Principal
	SystemUserID  string
	Name          *string
	Description   *string
	ExpiresIn     *int64
	ExpiresInUnit *string
}

type IssueAccessKeyOutput struct {
	AccessKey *domain.AccessKey
	Secret    domain.AccessKeySecret // the key's value, shown only now
}

func NewIssueAccessKeyUsecase(deps IssueAccessKeyDeps) *IssueAccessKeyUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &IssueAccessKeyUsecase{deps: deps}
}

func (u *IssueAccessKeyUsecase) Run(ctx context.Context, input IssueAccessKeyInput) (_ IssueAccessKeyOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.IssueAccessKeyUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return IssueAccessKeyOutput{}, ErrNotFound
	}
	name, err := domain.NewAccessKeyName(input.Name)
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}
	lifetime, err := domain.NewKeyLifetime(input.ExpiresIn, input.ExpiresInUnit)
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}
	creator, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}
	random, err := secret.RandomString(domain.AccessKeySecretRandomLength)
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}
	accessKeySecret, err := domain.NewAccessKeySecret(random)
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}
	accessKeyID, err := u.deps.SystemUserRepository.NextAccessKeyID(ctx)
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}

	var accessKey *domain.AccessKey
	err = u.deps.SystemUserRepository.Update(ctx, id, func(systemUser *domain.SystemUser) error {
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		if _, allowed := changerOf(input.Actor, systemUser); !allowed {
			// The key is not issued, so the refusal names the system user in the details.
			return audit.DenyWith(ErrNotAllowedIssueKey, actionCreateKey, nil, map[string]any{"system_user_id": input.SystemUserID})
		}
		var err error
		accessKey, err = systemUser.IssueAccessKey(accessKeyID, name, domain.NewDescription(input.Description),
			accessKeySecret, creator, lifetime, u.deps.Now())
		return err
	})
	if err != nil {
		return IssueAccessKeyOutput{}, err
	}
	return IssueAccessKeyOutput{AccessKey: accessKey, Secret: accessKeySecret}, nil
}
