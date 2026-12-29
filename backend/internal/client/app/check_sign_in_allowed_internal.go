package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckSignInAllowedInternalUsecase: the session context asks whether an app may sign a person in with
// the scopes (App.MaySignIn), at the authorization request and at each refresh.
type CheckSignInAllowedInternalUsecase struct {
	deps CheckSignInAllowedInternalDeps
}

type CheckSignInAllowedInternalDeps struct {
	AppRepository     domain.AppRepository
	ConsentRepository domain.ConsentRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type CheckSignInAllowedInternalInput struct {
	AppID     string
	AccountID int64
	Scopes    []APIScope
}

// APIScope names a scope and the API it belongs to; the standard scopes belong to the auth app's.
type APIScope struct {
	APIID string
	Scope string
}

type CheckSignInAllowedInternalOutput struct {
	Allowed bool
}

func NewCheckSignInAllowedInternalUsecase(deps CheckSignInAllowedInternalDeps) *CheckSignInAllowedInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &CheckSignInAllowedInternalUsecase{deps: deps}
}

// Run is not Allowed for an app that does not exist, or a scope that is not a scope name: nobody
// could have allowed it.
func (u *CheckSignInAllowedInternalUsecase) Run(ctx context.Context, in CheckSignInAllowedInternalInput) (_ CheckSignInAllowedInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.CheckSignInAllowedInternalUsecase.Run")
	id, scopes, err := consentValues(in.AppID, in.AccountID, in.Scopes)
	if err != nil {
		return CheckSignInAllowedInternalOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id.App())
	if err != nil || app == nil {
		return CheckSignInAllowedInternalOutput{}, err
	}
	consent, err := u.deps.ConsentRepository.Find(ctx, id)
	if err != nil {
		return CheckSignInAllowedInternalOutput{}, err
	}
	return CheckSignInAllowedInternalOutput{Allowed: app.MaySignIn(consent, scopes, u.deps.Now())}, nil
}
func consentValues(rawApp string, rawAccount int64, rawScopes []APIScope) (domain.ConsentID, []domain.APIScope, error) {
	app, err := domain.NewAppID(rawApp)
	if err != nil {
		return domain.ConsentID{}, nil, err
	}
	account, err := domain.NewAccountID(rawAccount)
	if err != nil {
		return domain.ConsentID{}, nil, err
	}
	id, err := domain.NewConsentID(app, account)
	if err != nil {
		return domain.ConsentID{}, nil, err
	}
	scopes := make([]domain.APIScope, len(rawScopes))
	for i, raw := range rawScopes {
		if scopes[i], err = domain.NewAPIScope(raw.APIID, raw.Scope); err != nil {
			return domain.ConsentID{}, nil, err
		}
	}
	return id, scopes, nil
}
