package app

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// UpdatePasswordUsecase: the signed-in user changes the password, giving the current one
// (PATCH /api/auth/password). Every session of the user is revoked, in the same transaction (ADR-023),
// the one that changed it too: whoever copied it must not go on (ADR-027 §5).
type UpdatePasswordUsecase struct{ deps UpdatePasswordDeps }

type UpdatePasswordDeps struct {
	AccountRepository  domain.AccountRepository
	PasswordHasherPort PasswordHasherPort
	SessionRevokerPort SessionRevokerPort
	// AuditLogPort records a wrong current password, which changes nothing.
	AuditLogPort AuditLogPort
}

type UpdatePasswordInput struct {
	Actor principal.Principal
	// Current nil is a wrong password.
	Current *string
	New     *string
}

func NewUpdatePasswordUsecase(deps UpdatePasswordDeps) *UpdatePasswordUsecase {
	return &UpdatePasswordUsecase{deps: deps}
}

func (u *UpdatePasswordUsecase) Run(ctx context.Context, input UpdatePasswordInput) (err error) {
	defer derrors.Wrap(&err, "account.UpdatePasswordUsecase.Run")
	id, err := domain.NewID(input.Actor.AccountID())
	if err != nil || input.Current == nil {
		return ErrWrongCurrentPassword
	}
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		if ok, _, err := u.deps.PasswordHasherPort.Verify(ctx, a.PasswordHash(), *input.Current); err != nil || !ok {
			return errIncorrectPassword
		}
		hash, err := newPasswordHash(ctx, u.deps.PasswordHasherPort, input.New)
		if err != nil {
			return err
		}
		if _, err := u.deps.SessionRevokerPort.RevokeAll(ctx, id.Int64()); err != nil {
			return err
		}
		return a.ChangePassword(id, hash)
	})
	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		return ErrWrongCurrentPassword
	case errors.Is(err, errIncorrectPassword):
		// Someone with the user's session may be guessing the password.
		err := u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionChangePassword, Target: userTargetID(id), Result: audit.Failure,
			Reason: "incorrect_password",
		})
		if err != nil {
			return err
		}
		return ErrWrongCurrentPassword
	}
	return err
}

// errIncorrectPassword rolls back the change; Run answers ErrWrongCurrentPassword.
var errIncorrectPassword = errors.New("incorrect current password")
