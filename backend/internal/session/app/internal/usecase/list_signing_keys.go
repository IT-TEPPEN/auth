package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ListSigningKeysUsecase: an administrator lists the keys with their purpose, state and schedule
// (GET /api/v3/signing-keys, K4-5, ADR-021 §8). Its dependencies come with its logic.
type ListSigningKeysUsecase struct{}

type ListSigningKeysInput struct {
	Actor principal.Principal
}

type ListSigningKeysOutput struct {
	Keys []ListedSigningKey
}

// ListedSigningKey never holds the private key.
type ListedSigningKey struct {
	Key   domain.SigningKey
	State domain.KeyState // at the time of the listing
}

func NewListSigningKeysUsecase() *ListSigningKeysUsecase { return &ListSigningKeysUsecase{} }

func (u *ListSigningKeysUsecase) Run(ctx context.Context, in ListSigningKeysInput) (_ ListSigningKeysOutput, err error) {
	defer derrors.Wrap(&err, "session.ListSigningKeysUsecase.Run")
	return ListSigningKeysOutput{}, ErrNotImplemented
}
