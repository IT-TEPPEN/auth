package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// SetAccessKeyActiveUsecase: an admin or a manager stops one of a system user's keys or lets it work
// again (PATCH /api/v2/system-users/{id}/access-keys/{key_id}). Without Active it only returns the key
// (still only to an admin or a manager). As in the Python version, a deleted system user's keys can be
// changed. A change that leaves the key as it was records nothing.
type SetAccessKeyActiveUsecase struct{ deps SetAccessKeyActiveDeps }

type SetAccessKeyActiveDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type SetAccessKeyActiveInput struct {
	Actor        principal.Principal
	SystemUserID string
	AccessKeyID  string
	Active       *bool // nil leaves the key as it is
}

type SetAccessKeyActiveOutput struct {
	AccessKey *domain.AccessKey
}

func NewSetAccessKeyActiveUsecase(deps SetAccessKeyActiveDeps) *SetAccessKeyActiveUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &SetAccessKeyActiveUsecase{deps: deps}
}

func (u *SetAccessKeyActiveUsecase) Run(ctx context.Context, input SetAccessKeyActiveInput) (_ SetAccessKeyActiveOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.SetAccessKeyActiveUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return SetAccessKeyActiveOutput{}, ErrNotFound
	}
	target := accessKeyTarget(input.AccessKeyID)

	// One transaction: Find locks the system user so that concurrent changes are not lost, and the
	// change and its audit record are saved together (ADR-012).
	var accessKey *domain.AccessKey
	err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedUpdateKey, actionUpdateKey, target, map[string]any{"system_user_id": input.SystemUserID})
		}

		// The key is looked for only after the permission check, so that someone who may not change
		// the system user learns nothing about its keys.
		accessKeyID, err := domain.NewAccessKeyID(input.AccessKeyID)
		if err != nil {
			return domain.ErrAccessKeyNotFound
		}
		now := u.deps.Now()
		if accessKey, err = systemUser.AccessKey(accessKeyID, now); err != nil {
			return err
		}
		if input.Active == nil {
			return nil
		}
		before := accessKey.IsActive()
		if accessKey, err = systemUser.SetAccessKeyActive(accessKeyID, *input.Active, now); err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}

		after := accessKey.IsActive()
		if before == after {
			return nil
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionUpdateKey, Target: target, Result: audit.Success,
			Details: map[string]any{
				"system_user_id": input.SystemUserID,
				"before":         map[string]any{"is_active": before}, "after": map[string]any{"is_active": after},
			},
		})
	})
	if err != nil {
		return SetAccessKeyActiveOutput{}, err
	}
	return SetAccessKeyActiveOutput{AccessKey: accessKey}, nil
}
