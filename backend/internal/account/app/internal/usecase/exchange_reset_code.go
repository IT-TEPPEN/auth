package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ExchangeResetCodeUsecase trades the code of an emailed link for a token that sets the new password
// (GET /api/auth/validate-code). The link works once.
type ExchangeResetCodeUsecase struct{ deps ExchangeResetCodeDeps }

type ExchangeResetCodeDeps struct {
	AccountRepository domain.AccountRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ExchangeResetCodeInput struct {
	Code string
}

type ExchangeResetCodeOutput struct {
	Token     string
	ExpiresAt time.Time
}

func NewExchangeResetCodeUsecase(deps ExchangeResetCodeDeps) *ExchangeResetCodeUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ExchangeResetCodeUsecase{deps: deps}
}

func (u *ExchangeResetCodeUsecase) Run(ctx context.Context, input ExchangeResetCodeInput) (_ ExchangeResetCodeOutput, err error) {
	defer derrors.Wrap(&err, "account.ExchangeResetCodeUsecase.Run")
	used, err := domain.NewTokenSecret(input.Code)
	if err != nil {
		return ExchangeResetCodeOutput{}, ErrPasswordTokenNotFound
	}
	a, err := u.deps.AccountRepository.FindByPasswordLink(ctx, used)
	if err != nil {
		return ExchangeResetCodeOutput{}, err
	}
	if a == nil {
		return ExchangeResetCodeOutput{}, ErrPasswordTokenNotFound
	}
	next, err := newTokenSecret()
	if err != nil {
		return ExchangeResetCodeOutput{}, err
	}
	var expiresAt time.Time
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(ctx context.Context, a *domain.Account) error {
		now := u.deps.Now()
		if err := a.OpenPasswordLink(used, next, now); err != nil {
			return err
		}
		link, _ := a.PasswordLink(next, now, domain.PurposeSetNewPassword)
		expiresAt = link.ExpiresAt()
		return nil
	})
	if errors.Is(err, domain.ErrAccountNotFound) || errors.Is(err, domain.ErrPasswordTokenNotFound) {
		return ExchangeResetCodeOutput{}, ErrPasswordTokenNotFound
	}
	if err != nil {
		return ExchangeResetCodeOutput{}, err
	}
	return ExchangeResetCodeOutput{Token: next.Reveal(), ExpiresAt: expiresAt}, nil
}
