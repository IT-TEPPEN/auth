package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// UpdatePasswordUsecase: the signed-in user changes the password, giving the current one
// (PATCH /api/auth/password).
type UpdatePasswordUsecase struct{ deps UpdatePasswordDeps }

type UpdatePasswordDeps struct {
	AccountRepository  domain.AccountRepository
	PasswordHasherPort port.PasswordHasherPort
	// AuditLogPort records a wrong current password, which changes nothing.
	AuditLogPort port.AuditLogPort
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
	a, err := findActor(ctx, u.deps.AccountRepository, input.Actor)
	if errors.Is(err, ErrAccountNotFound) || (err == nil && input.Current == nil) {
		return ErrWrongCurrentPassword
	}
	if err != nil {
		return err
	}
	if ok, _, err := u.deps.PasswordHasherPort.Verify(ctx, a.PasswordHash(), *input.Current); err != nil || !ok {
		// Someone with the user's session may be guessing the password.
		err := u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionChangePassword, Target: userTarget(a), Result: audit.Failure,
			Reason: "incorrect_password",
		})
		if err != nil {
			return err
		}
		return ErrWrongCurrentPassword
	}
	hash, err := newPasswordHash(ctx, u.deps.PasswordHasherPort, input.New)
	if err != nil {
		return err
	}
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(a *domain.Account) error { return a.ChangePassword(a.ID(), hash) })
	if errors.Is(err, domain.ErrAccountNotFound) {
		return ErrWrongCurrentPassword
	}
	return err
}
