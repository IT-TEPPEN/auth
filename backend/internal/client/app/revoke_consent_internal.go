package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RevokeConsentInternalUsecase: the session context takes back what a person allowed an app (ADR-026
// §5), and stops the app's tokens itself. It checks no permission: the caller checks the person is the
// one signed in.
type RevokeConsentInternalUsecase struct{ deps RevokeConsentInternalDeps }

type RevokeConsentInternalDeps struct {
	ConsentRepository domain.ConsentRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RevokeConsentInternalInput struct {
	AppID     string
	AccountID int64
}

func NewRevokeConsentInternalUsecase(deps RevokeConsentInternalDeps) *RevokeConsentInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RevokeConsentInternalUsecase{deps: deps}
}

// Run does nothing if the person allowed the app nothing.
func (u *RevokeConsentInternalUsecase) Run(ctx context.Context, in RevokeConsentInternalInput) (err error) {
	defer derrors.Wrap(&err, "client.RevokeConsentInternalUsecase.Run")
	id, _, err := consentValues(in.AppID, in.AccountID, nil)
	if err != nil {
		return err
	}
	return u.deps.ConsentRepository.Update(ctx, id, func(c *domain.Consent) { c.Revoke(u.deps.Now()) })
}
