package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckSignInAllowedUsecase: the session context asks whether an app may sign a person in with the
// scopes (App.MaySignIn), at the authorization request and at each refresh. It checks no permission:
// the caller does.
type CheckSignInAllowedUsecase struct{ deps CheckSignInAllowedDeps }

type CheckSignInAllowedDeps struct {
	AppRepository     domain.AppRepository
	ConsentRepository domain.ConsentRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type CheckSignInAllowedInput struct {
	AppID     string
	AccountID int64
	Scopes    []string
}

type CheckSignInAllowedOutput struct {
	Allowed bool
}

func NewCheckSignInAllowedUsecase(deps CheckSignInAllowedDeps) *CheckSignInAllowedUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &CheckSignInAllowedUsecase{deps: deps}
}

// Run is not Allowed for an app that does not exist, or a scope that is not a scope name: nobody
// could have allowed it.
func (u *CheckSignInAllowedUsecase) Run(ctx context.Context, in CheckSignInAllowedInput) (_ CheckSignInAllowedOutput, err error) {
	defer derrors.Wrap(&err, "client.CheckSignInAllowedUsecase.Run")
	id, scopes, err := consentValues(in.AppID, in.AccountID, in.Scopes)
	if err != nil {
		return CheckSignInAllowedOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id.App())
	if err != nil || app == nil {
		return CheckSignInAllowedOutput{}, err
	}
	consent, err := u.deps.ConsentRepository.Find(ctx, id)
	if err != nil {
		return CheckSignInAllowedOutput{}, err
	}
	return CheckSignInAllowedOutput{Allowed: app.MaySignIn(consent, scopes, u.deps.Now())}, nil
}
func consentValues(rawApp string, rawAccount int64, rawScopes []string) (domain.ConsentID, []domain.ScopeName, error) {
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
	scopes := make([]domain.ScopeName, len(rawScopes))
	for i, raw := range rawScopes {
		if scopes[i], err = domain.NewScopeName(raw); err != nil {
			return domain.ConsentID{}, nil, err
		}
	}
	return id, scopes, nil
}
