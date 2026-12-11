package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RevokeSigningKeyUsecase: an administrator stops a leaked key at once (POST
// /api/v3/signing-keys/{kid}/revoke, K4-5, ADR-021 §4 and §8). Its dependencies come with its
// logic.
type RevokeSigningKeyUsecase struct{}

type RevokeSigningKeyInput struct {
	Actor principal.Principal
	KeyID string // the kid from the path, not checked yet
}

func NewRevokeSigningKeyUsecase() *RevokeSigningKeyUsecase { return &RevokeSigningKeyUsecase{} }

func (u *RevokeSigningKeyUsecase) Run(ctx context.Context, in RevokeSigningKeyInput) (err error) {
	defer derrors.Wrap(&err, "session.RevokeSigningKeyUsecase.Run")
	return ErrNotImplemented
}
