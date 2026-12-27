package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RevokeAllSessionsUsecase deletes every refresh session of an account, for this application and
// the others, and ends its sign-ins (ADR-027 §5). The account context runs it when the account is
// deactivated or deleted, and records the count of refresh sessions itself.
type RevokeAllSessionsUsecase struct{ deps RevokeAllSessionsDeps }

type RevokeAllSessionsDeps struct {
	RefreshSessionRepository domain.RefreshSessionRepository
	SignInRepository         domain.SignInRepository
}

type RevokeAllSessionsInput struct {
	AccountID int64
}

type RevokeAllSessionsOutput struct {
	Revoked int64
}

func NewRevokeAllSessionsUsecase(deps RevokeAllSessionsDeps) *RevokeAllSessionsUsecase {
	return &RevokeAllSessionsUsecase{deps: deps}
}

func (u *RevokeAllSessionsUsecase) Run(ctx context.Context, input RevokeAllSessionsInput) (_ RevokeAllSessionsOutput, err error) {
	defer derrors.Wrap(&err, "session.RevokeAllSessionsUsecase.Run")
	id, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return RevokeAllSessionsOutput{}, err
	}
	if _, err := u.deps.SignInRepository.EndAll(ctx, id); err != nil {
		return RevokeAllSessionsOutput{}, err
	}
	revoked, err := u.deps.RefreshSessionRepository.DeleteAll(ctx, id)
	if err != nil {
		return RevokeAllSessionsOutput{}, err
	}
	return RevokeAllSessionsOutput{Revoked: revoked}, nil
}
