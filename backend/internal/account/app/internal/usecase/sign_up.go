package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// SignUpUsecase: anyone creates an account with an email and a password (POST /api/auth/sign-up).
type SignUpUsecase struct{ deps SignUpDeps }

type SignUpDeps struct {
	AccountRepository       domain.AccountRepository
	SignInAttemptRepository domain.SignInAttemptRepository
	PasswordHasherPort      port.PasswordHasherPort
}

type SignUpInput struct {
	Email    string
	Password string
}

type SignUpOutput struct {
	Account *domain.Account
}

func NewSignUpUsecase(deps SignUpDeps) *SignUpUsecase {
	return &SignUpUsecase{deps: deps}
}

func (u *SignUpUsecase) Run(ctx context.Context, input SignUpInput) (_ SignUpOutput, err error) {
	defer derrors.Wrap(&err, "account.SignUpUsecase.Run")
	email, pw, err := domain.ValidateSignUp(input.Email, input.Password)
	if err != nil {
		return SignUpOutput{}, err
	}
	hash, err := u.deps.PasswordHasherPort.Hash(ctx, pw)
	if err != nil {
		return SignUpOutput{}, err
	}
	id, err := u.deps.AccountRepository.NextID(ctx)
	if err != nil {
		return SignUpOutput{}, err
	}
	a, err := domain.SignUp(id, email, hash)
	if err != nil {
		return SignUpOutput{}, err
	}
	if err := u.deps.AccountRepository.Create(ctx, a); err != nil {
		return SignUpOutput{}, err
	}
	// A sign-up is kept as a successful attempt without the origin, as the records have been (ADR-017).
	if err := u.deps.SignInAttemptRepository.Record(ctx, domain.SucceededAttempt(email.String(), domain.NewOrigin("", ""))); err != nil {
		return SignUpOutput{}, err
	}
	return SignUpOutput{Account: a}, nil
}
