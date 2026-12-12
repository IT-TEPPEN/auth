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

// RemoveAccessKeyUsecase: an admin or a manager removes one of a system user's keys
// (DELETE /api/v2/system-users/{id}/access-keys/{key_id}). As in the Python version, a deleted system
// user's keys can be removed. An expired key cannot be removed (domain.ErrAccessKeyNotFound).
type RemoveAccessKeyUsecase struct{ deps RemoveAccessKeyDeps }

type RemoveAccessKeyDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RemoveAccessKeyInput struct {
	Actor        principal.Principal
	SystemUserID string
	AccessKeyID  string
}

func NewRemoveAccessKeyUsecase(deps RemoveAccessKeyDeps) *RemoveAccessKeyUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &RemoveAccessKeyUsecase{deps: deps}
}

func (u *RemoveAccessKeyUsecase) Run(ctx context.Context, input RemoveAccessKeyInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.RemoveAccessKeyUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return ErrNotFound
	}
	target := accessKeyTarget(input.AccessKeyID)

	// One transaction: Find locks the system user so that concurrent changes are not lost, and the
	// removal and its audit record are saved together (ADR-012).
	return u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedRemoveKey, actionDeleteKey, target, map[string]any{"system_user_id": input.SystemUserID})
		}

		// The key is looked for only after the permission check, so that someone who may not change
		// the system user learns nothing about its keys.
		accessKeyID, err := domain.NewAccessKeyID(input.AccessKeyID)
		if err != nil {
			return domain.ErrAccessKeyNotFound
		}
		now := u.deps.Now()
		accessKey, err := systemUser.AccessKey(accessKeyID, now)
		if err != nil {
			return err
		}
		if err := systemUser.RemoveAccessKey(accessKeyID, now); err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionDeleteKey, Target: target, Result: audit.Success,
			Details: map[string]any{"system_user_id": input.SystemUserID, "name": accessKey.Name().String()},
		})
	})
}
