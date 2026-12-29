package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListConsentsInternalUsecase: the session context reads what a person allows each app now, for the
// person's own list (ADR-026 §5).
type ListConsentsInternalUsecase struct{ deps ListConsentsInternalDeps }

type ListConsentsInternalDeps struct {
	ConsentRepository domain.ConsentRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ListConsentsInternalInput struct {
	AccountID int64
}

type ListConsentsInternalOutput struct {
	Consents []AppConsent
}

type AppConsent struct {
	AppID  string
	Scopes []APIScope // with offline_access while it lasts
}

func NewListConsentsInternalUsecase(deps ListConsentsInternalDeps) *ListConsentsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ListConsentsInternalUsecase{deps: deps}
}

func (u *ListConsentsInternalUsecase) Run(ctx context.Context, in ListConsentsInternalInput) (_ ListConsentsInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.ListConsentsInternalUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return ListConsentsInternalOutput{}, err
	}
	consents, err := u.deps.ConsentRepository.ListByAccount(ctx, account)
	if err != nil {
		return ListConsentsInternalOutput{}, err
	}
	var out ListConsentsInternalOutput
	for _, c := range consents {
		consent := AppConsent{AppID: c.ID().App().String()}
		for _, s := range c.ScopesAt(u.deps.Now()) {
			consent.Scopes = append(consent.Scopes, APIScope{APIID: s.API().String(), Scope: s.Name().String()})
		}
		out.Consents = append(out.Consents, consent)
	}
	return out, nil
}
