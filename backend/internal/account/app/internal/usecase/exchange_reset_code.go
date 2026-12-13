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
	AccountRepository       domain.AccountRepository
	PasswordTokenRepository domain.PasswordTokenRepository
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
	code, err := domain.NewTokenSecret(input.Code)
	if err != nil {
		return ExchangeResetCodeOutput{}, ErrPasswordTokenNotFound
	}
	used, err := u.deps.PasswordTokenRepository.Find(ctx, code, domain.LinkPurposes()...)
	if err != nil {
		return ExchangeResetCodeOutput{}, err
	}
	if used == nil {
		return ExchangeResetCodeOutput{}, ErrPasswordTokenNotFound
	}
	secret, err := newTokenSecret()
	if err != nil {
		return ExchangeResetCodeOutput{}, err
	}
	var next domain.PasswordToken
	err = u.deps.AccountRepository.Update(ctx, used.AccountID(), func(a *domain.Account) error {
		// A link sent before the account was deactivated no longer works.
		if !a.IsActive() {
			return ErrPasswordTokenNotFound
		}
		link, err := a.OpenPasswordLink(*used, secret, u.deps.Now())
		next = link
		return err
	})
	if errors.Is(err, domain.ErrAccountNotFound) || errors.Is(err, domain.ErrPasswordTokenNotFound) {
		return ExchangeResetCodeOutput{}, ErrPasswordTokenNotFound
	}
	if err != nil {
		return ExchangeResetCodeOutput{}, err
	}
	return ExchangeResetCodeOutput{Token: next.ID().Reveal(), ExpiresAt: next.ExpiresAt()}, nil
}
