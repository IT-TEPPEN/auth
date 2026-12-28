package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetKeyStatusUsecase: an app asks, signing with its key, whether the key is approved
// (POST /oauth2/key-status, ADR-026 §8).
type GetKeyStatusUsecase struct{ deps GetKeyStatusDeps }

type GetKeyStatusDeps struct {
	AppRepository       domain.AppRepository
	ClientAssertionPort port.ClientAssertionPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type GetKeyStatusInput struct {
	ClientID  string
	Assertion string // signed with the key, which is in its header
}

type GetKeyStatusOutput struct {
	Status domain.KeyStatus
}

func NewGetKeyStatusUsecase(deps GetKeyStatusDeps) *GetKeyStatusUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &GetKeyStatusUsecase{deps: deps}
}

// Run returns domain.ErrAppNotFound for an unknown client_id.
func (u *GetKeyStatusUsecase) Run(ctx context.Context, in GetKeyStatusInput) (_ GetKeyStatusOutput, err error) {
	defer derrors.Wrap(&err, "client.GetKeyStatusUsecase.Run")
	appID, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return GetKeyStatusOutput{}, domain.ErrAppNotFound
	}
	key, err := u.deps.ClientAssertionPort.KeyOf(ctx, in.Assertion, appID)
	if err != nil {
		return GetKeyStatusOutput{}, err
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return GetKeyStatusOutput{}, err
	}
	if app == nil {
		return GetKeyStatusOutput{}, domain.ErrAppNotFound
	}
	return GetKeyStatusOutput{Status: app.KeyStatus(key, u.deps.Now())}, nil
}
