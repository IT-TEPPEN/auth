package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ResetPasswordUsecase sets the new password with the token that ExchangeResetCodeUsecase gave
// (POST /api/auth/reset-password). The token works once; an invalid password keeps it.
type ResetPasswordUsecase struct{ deps ResetPasswordDeps }

type ResetPasswordDeps struct {
	AccountRepository       domain.AccountRepository
	PasswordTokenRepository domain.PasswordTokenRepository
	PasswordHasherPort      port.PasswordHasherPort
}

type ResetPasswordInput struct {
	Token    string
	Password string
}

func NewResetPasswordUsecase(deps ResetPasswordDeps) *ResetPasswordUsecase {
	return &ResetPasswordUsecase{deps: deps}
}

func (u *ResetPasswordUsecase) Run(ctx context.Context, input ResetPasswordInput) (err error) {
	defer derrors.Wrap(&err, "account.ResetPasswordUsecase.Run")
	token, err := domain.NewTokenSecret(input.Token)
	if err != nil {
		return ErrPasswordTokenNotFound
	}
	link, err := u.deps.PasswordTokenRepository.Find(ctx, token, domain.PurposeSetNewPassword)
	if err != nil {
		return err
	}
	if link == nil {
		return ErrPasswordTokenNotFound
	}
	err = u.deps.AccountRepository.Update(ctx, link.AccountID(), func(a *domain.Account) error {
		if !a.IsActive() {
			return ErrPasswordTokenNotFound
		}
		hash, err := newPasswordHash(ctx, u.deps.PasswordHasherPort, &input.Password)
		if err != nil {
			return err
		}
		return a.ResetPassword(*link, hash)
	})
	if errors.Is(err, domain.ErrAccountNotFound) || errors.Is(err, domain.ErrPasswordTokenNotFound) {
		return ErrPasswordTokenNotFound
	}
	return err
}
