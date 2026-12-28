package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// StopAppTokensInternalUsecase stops every refresh token of an app (ADR-027 §5). The client context
// runs it when an administrator stops the app, and records that itself.
type StopAppTokensInternalUsecase struct{ deps StopAppTokensInternalDeps }

type StopAppTokensInternalDeps struct {
	RefreshTokenRepository domain.RefreshTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type StopAppTokensInternalInput struct {
	ClientID string
}

func NewStopAppTokensInternalUsecase(deps StopAppTokensInternalDeps) *StopAppTokensInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &StopAppTokensInternalUsecase{deps: deps}
}

func (u *StopAppTokensInternalUsecase) Run(ctx context.Context, in StopAppTokensInternalInput) (err error) {
	defer derrors.Wrap(&err, "session.StopAppTokensInternalUsecase.Run")
	client, err := domain.NewClientID(in.ClientID)
	if err != nil {
		return err
	}
	return u.deps.RefreshTokenRepository.StopAllOfClient(ctx, client, u.deps.Now())
}
