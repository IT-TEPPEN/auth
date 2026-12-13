package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
)

// GetLegacyJWKSUsecase returns the public keys of legacy-format access tokens (GET /api/tokens/jwks).
type GetLegacyJWKSUsecase struct{ deps GetLegacyJWKSDeps }

type GetLegacyJWKSDeps struct {
	LegacyJWKSPort port.LegacyJWKSPort
}

type GetLegacyJWKSOutput struct {
	Keys []port.JWK
}

func NewGetLegacyJWKSUsecase(deps GetLegacyJWKSDeps) *GetLegacyJWKSUsecase {
	return &GetLegacyJWKSUsecase{deps: deps}
}

func (u *GetLegacyJWKSUsecase) Run(ctx context.Context) (_ GetLegacyJWKSOutput, err error) {
	defer derrors.Wrap(&err, "session.GetLegacyJWKSUsecase.Run")
	keys, err := u.deps.LegacyJWKSPort.JWKS(ctx)
	if err != nil {
		return GetLegacyJWKSOutput{}, err
	}
	return GetLegacyJWKSOutput{Keys: keys}, nil
}
