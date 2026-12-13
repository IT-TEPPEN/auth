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
	AccountRepository          domain.AccountRepository
	VerificationCodeRepository domain.VerificationCodeRepository
	NotifierPort               port.NotifierPort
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
	a, err := findActor(ctx, u.deps.AccountRepository, input.Actor)
	if err != nil {
		return err
	}
	c, err := u.deps.VerificationCodeRepository.Find(ctx, a.ID())
	if err != nil {
		return err
	}
	if c == nil {
		return ErrNoVerificationCode
	}
	reissue, err := newSixDigitCode()
	if err != nil {
		return err
	}
	var result domain.CheckResult
	// A mistake is kept (and recorded) too: change returns no error for it.
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(a *domain.Account) error {
		r, err := a.VerifyEmail(a.ID(), c, input.Code, u.deps.Now(), reissue)
		result = r
		return err
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return ErrAccountNotFound
	}
	if err != nil {
		return err
	}
	switch result {
	case domain.CodeVerified:
		return nil
	case domain.CodeReissue:
		if err := u.deps.NotifierPort.Notify(ctx, domain.VerificationCodeIssued(a.Email(), reissue)); err != nil {
			return err
		}
		return ErrVerificationCodeReissued
	}
	return ErrVerificationCodeMismatch
}
