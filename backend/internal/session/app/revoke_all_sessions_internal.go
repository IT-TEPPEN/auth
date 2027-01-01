package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RevokeAllSessionsInternalUsecase deletes every refresh session of an account, for this application and
// the others, and revokes its sign-ins (ADR-027 §5). The account context runs it when the account is
// deactivated or deleted, recording the count of refresh sessions itself, and when its password changes.
type RevokeAllSessionsInternalUsecase struct{ deps RevokeAllSessionsInternalDeps }

type RevokeAllSessionsInternalDeps struct {
	RefreshSessionRepository domain.RefreshSessionRepository
	SignInRepository         domain.SignInRepository
}

type RevokeAllSessionsInternalInput struct {
	AccountID int64
}

type RevokeAllSessionsInternalOutput struct {
	Revoked int64
}

func NewRevokeAllSessionsInternalUsecase(deps RevokeAllSessionsInternalDeps) *RevokeAllSessionsInternalUsecase {
	return &RevokeAllSessionsInternalUsecase{deps: deps}
}

func (u *RevokeAllSessionsInternalUsecase) Run(ctx context.Context, input RevokeAllSessionsInternalInput) (_ RevokeAllSessionsInternalOutput, err error) {
	defer derrors.Wrap(&err, "session.RevokeAllSessionsInternalUsecase.Run")
	id, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return RevokeAllSessionsInternalOutput{}, err
	}
	if err := u.deps.SignInRepository.RevokeAll(ctx, id); err != nil {
		return RevokeAllSessionsInternalOutput{}, err
	}
	revoked, err := u.deps.RefreshSessionRepository.DeleteAll(ctx, id)
	if err != nil {
		return RevokeAllSessionsInternalOutput{}, err
	}
	return RevokeAllSessionsInternalOutput{Revoked: revoked}, nil
}
