package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// findActor returns the signed-in user's account; none (or a system user) is ErrAccountNotFound.
func findActor(ctx context.Context, accounts domain.AccountRepository, actor principal.Principal) (*domain.Account, error) {
	id, err := domain.NewID(actor.AccountID())
	if err != nil {
		return nil, ErrAccountNotFound
	}
	a, err := accounts.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, ErrAccountNotFound
	}
	return a, nil
}

// newTokenSecret makes the random secret of a link.
func newTokenSecret() (domain.TokenSecret, error) {
	raw, err := secret.RandomString(64)
	if err != nil {
		return domain.TokenSecret{}, err
	}
	return domain.NewTokenSecret(raw)
}

func newPasswordHash(ctx context.Context, hasher port.PasswordHasherPort, plain *string) (domain.PasswordHash, error) {
	pw, err := domain.ValidateNewPassword(plain)
	if err != nil {
		return domain.PasswordHash{}, err
	}
	return hasher.Hash(ctx, pw)
}

func newSixDigitCode() (domain.SixDigitCode, error) {
	raw, err := secret.RandomDigits(6)
	if err != nil {
		return domain.SixDigitCode{}, err
	}
	return domain.NewSixDigitCode(raw)
}
