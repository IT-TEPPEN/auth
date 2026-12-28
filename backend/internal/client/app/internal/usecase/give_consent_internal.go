package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GiveConsentInternalUsecase: the session context keeps what a person allowed an app on the consent screen
// (ADR-026 §5). It checks no permission: the caller checks the person is the one signed in.
type GiveConsentInternalUsecase struct{ deps GiveConsentInternalDeps }

type GiveConsentInternalDeps struct {
	ConsentRepository domain.ConsentRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type GiveConsentInternalInput struct {
	AppID     string
	AccountID int64
	Scopes    []string
}

func NewGiveConsentInternalUsecase(deps GiveConsentInternalDeps) *GiveConsentInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &GiveConsentInternalUsecase{deps: deps}
}

func (u *GiveConsentInternalUsecase) Run(ctx context.Context, in GiveConsentInternalInput) (err error) {
	defer derrors.Wrap(&err, "client.GiveConsentInternalUsecase.Run")
	id, scopes, err := consentValues(in.AppID, in.AccountID, in.Scopes)
	if err != nil {
		return err
	}
	return u.deps.ConsentRepository.Update(ctx, id, func(c *domain.Consent) { c.Give(scopes, u.deps.Now()) })
}
