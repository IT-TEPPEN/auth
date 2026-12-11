package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RotateSigningKeysUsecase: an administrator makes the next key sign now instead of waiting for
// the schedule (POST /api/v3/signing-keys/rotate, K4-5, ADR-021 §8). Its dependencies come with
// its logic.
type RotateSigningKeysUsecase struct{}

type RotateSigningKeysInput struct {
	Actor principal.Principal
}

func NewRotateSigningKeysUsecase() *RotateSigningKeysUsecase { return &RotateSigningKeysUsecase{} }

func (u *RotateSigningKeysUsecase) Run(ctx context.Context, in RotateSigningKeysInput) (err error) {
	defer derrors.Wrap(&err, "session.RotateSigningKeysUsecase.Run")
	return ErrNotImplemented
}
