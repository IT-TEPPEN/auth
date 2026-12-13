package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ResetPasswordUsecase sets the new password with the token that ExchangeResetCodeUsecase gave
// (POST /api/auth/reset-password). The token works once; an invalid password keeps it.
type ResetPasswordUsecase struct{ deps ResetPasswordDeps }

type ResetPasswordDeps struct {
	AccountRepository  domain.AccountRepository
	PasswordHasherPort port.PasswordHasherPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ResetPasswordInput struct {
	Token    string
	Password string
}

func NewResetPasswordUsecase(deps ResetPasswordDeps) *ResetPasswordUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ResetPasswordUsecase{deps: deps}
}

func (u *ResetPasswordUsecase) Run(ctx context.Context, input ResetPasswordInput) (err error) {
	defer derrors.Wrap(&err, "account.ResetPasswordUsecase.Run")
	token, err := domain.NewTokenSecret(input.Token)
	if err != nil {
		return ErrPasswordTokenNotFound
	}
	a, err := u.deps.AccountRepository.FindByPasswordLink(ctx, token)
	if err != nil {
		return err
	}
	if a == nil {
		return ErrPasswordTokenNotFound
	}
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(ctx context.Context, a *domain.Account) error {
		now := u.deps.Now()
		// A bad link is answered before a bad password.
		if _, ok := a.PasswordLink(token, now, domain.PurposeSetNewPassword); !ok {
			return domain.ErrPasswordTokenNotFound
		}
		hash, err := newPasswordHash(ctx, u.deps.PasswordHasherPort, &input.Password)
		if err != nil {
			return err
		}
		return a.ResetPassword(token, hash, now)
	})
	if errors.Is(err, domain.ErrAccountNotFound) || errors.Is(err, domain.ErrPasswordTokenNotFound) {
		return ErrPasswordTokenNotFound
	}
	return err
}
