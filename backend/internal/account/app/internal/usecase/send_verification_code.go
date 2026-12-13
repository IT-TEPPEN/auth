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

// SendVerificationCodeUsecase mails a new code to the signed-in user's address
// (POST /api/auth/validate-code).
type SendVerificationCodeUsecase struct{ deps SendVerificationCodeDeps }

type SendVerificationCodeDeps struct {
	AccountRepository domain.AccountRepository
	NotifierPort      port.NotifierPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SendVerificationCodeInput struct {
	Actor principal.Principal
}

func NewSendVerificationCodeUsecase(deps SendVerificationCodeDeps) *SendVerificationCodeUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SendVerificationCodeUsecase{deps: deps}
}

func (u *SendVerificationCodeUsecase) Run(ctx context.Context, input SendVerificationCodeInput) (err error) {
	defer derrors.Wrap(&err, "account.SendVerificationCodeUsecase.Run")
	id, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return ErrAccountNotFound
	}
	code, err := newSixDigitCode()
	if err != nil {
		return err
	}
	c, err := domain.NewVerificationCode(id, code, u.deps.Now())
	if err != nil {
		return err
	}
	var email domain.Email
	err = u.deps.AccountRepository.Update(ctx, id, func(a *domain.Account) error {
		email = a.Email()
		return a.IssueVerificationCode(id, c)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return ErrAccountNotFound
	}
	if err != nil {
		return err
	}
	return u.deps.NotifierPort.Notify(ctx, domain.VerificationCodeIssued(email, code))
}
