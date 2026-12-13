package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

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

// unusablePassword hashes a random password that nobody knows.
func unusablePassword(ctx context.Context, hasher port.PasswordHasherPort) (domain.PasswordHash, error) {
	random, err := secret.RandomString(32)
	if err != nil {
		return domain.PasswordHash{}, err
	}
	pw, err := domain.NewPassword(random)
	if err != nil {
		return domain.PasswordHash{}, err
	}
	return hasher.Hash(ctx, pw)
}
