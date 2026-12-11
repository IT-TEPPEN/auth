package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
)

// GetStandardJWKSUsecase: other applications fetch the public keys that verify standard-format
// tokens (GET /.well-known/jwks.json, B1, ADR-021 §8). No sign-in. Its dependencies come with its
// logic.
type GetStandardJWKSUsecase struct{}

type GetStandardJWKSOutput struct {
	Keys []port.JWK
}

func NewGetStandardJWKSUsecase() *GetStandardJWKSUsecase { return &GetStandardJWKSUsecase{} }

func (u *GetStandardJWKSUsecase) Run(ctx context.Context) (_ GetStandardJWKSOutput, err error) {
	defer derrors.Wrap(&err, "session.GetStandardJWKSUsecase.Run")
	return GetStandardJWKSOutput{}, ErrNotImplemented
}
