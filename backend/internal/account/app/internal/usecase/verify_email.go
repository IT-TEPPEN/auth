package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// VerifyEmailUsecase checks the code the signed-in user received (POST /api/auth/validate-email).
// After too many mistakes it mails a new code.
type VerifyEmailUsecase struct{ deps VerifyEmailDeps }

type VerifyEmailDeps struct {
	AccountRepository domain.AccountRepository
	NotifierPort      port.NotifierPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type VerifyEmailInput struct {
	Actor principal.Principal
	// Code nil is a mistake that is not counted.
	Code *string
}

func NewVerifyEmailUsecase(deps VerifyEmailDeps) *VerifyEmailUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &VerifyEmailUsecase{deps: deps}
}

func (u *VerifyEmailUsecase) Run(ctx context.Context, input VerifyEmailInput) (err error) {
	defer derrors.Wrap(&err, "account.VerifyEmailUsecase.Run")
	id, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return ErrAccountNotFound
	}
	reissue, err := newSixDigitCode()
	if err != nil {
		return err
	}
	var (
		email  domain.Email
		result domain.CheckResult
	)
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		email = a.Email()
		r, err := a.VerifyEmail(id, input.Code, u.deps.Now(), reissue)
		result = r
		return err
	})
	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		return ErrAccountNotFound
	case errors.Is(err, domain.ErrNoVerificationCode):
		return ErrNoVerificationCode
	case err != nil:
		return err
	}
	switch result {
	case domain.CodeVerified:
		return nil
	case domain.CodeReissue:
		if err := u.deps.NotifierPort.Notify(ctx, domain.VerificationCodeIssued(email, reissue)); err != nil {
			return err
		}
		return ErrVerificationCodeReissued
	}
	return ErrVerificationCodeMismatch
}
