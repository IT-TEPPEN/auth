package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RemoveMySessionUsecase deletes the actor's sessions with the key. A key of someone else's session
// deletes nothing.
type RemoveMySessionUsecase struct{ deps RemoveMySessionDeps }

type RemoveMySessionDeps struct {
	RefreshSessionRepository domain.RefreshSessionRepository
}

type RemoveMySessionInput struct {
	Actor principal.Principal
	Key   string
}

func NewRemoveMySessionUsecase(deps RemoveMySessionDeps) *RemoveMySessionUsecase {
	return &RemoveMySessionUsecase{deps: deps}
}

func (u *RemoveMySessionUsecase) Run(ctx context.Context, input RemoveMySessionInput) (err error) {
	defer derrors.Wrap(&err, "session.RemoveMySessionUsecase.Run")
	id, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return nil
	}
	key, err := domain.NewSessionKey(input.Key)
	if err != nil {
		return nil
	}
	return u.deps.RefreshSessionRepository.DeleteByKey(ctx, id, key, func(_ context.Context, session *domain.RefreshSession) error {
		session.Remove(id)
		return nil
	})
}
