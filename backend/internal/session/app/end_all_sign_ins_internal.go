package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// EndAllSignInsInternalUsecase signs an account out everywhere: it ends its sign-ins and deletes every
// refresh session. Unlike RevokeAllSessionsInternalUsecase, what the person allowed apps to do while
// away (offline_access) goes on. The account context runs it when the password changes (ADR-027 §5).
type EndAllSignInsInternalUsecase struct{ deps EndAllSignInsInternalDeps }

type EndAllSignInsInternalDeps struct {
	RefreshSessionRepository domain.RefreshSessionRepository
	SignInRepository         domain.SignInRepository
}

type EndAllSignInsInternalInput struct {
	AccountID int64
}

func NewEndAllSignInsInternalUsecase(deps EndAllSignInsInternalDeps) *EndAllSignInsInternalUsecase {
	return &EndAllSignInsInternalUsecase{deps: deps}
}

func (u *EndAllSignInsInternalUsecase) Run(ctx context.Context, input EndAllSignInsInternalInput) (err error) {
	defer derrors.Wrap(&err, "session.EndAllSignInsInternalUsecase.Run")
	id, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return err
	}
	if err := u.deps.SignInRepository.EndAll(ctx, id); err != nil {
		return err
	}
	_, err = u.deps.RefreshSessionRepository.DeleteAll(ctx, id)
	return err
}
