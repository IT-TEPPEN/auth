package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckConsentUsecase: the session context asks whether a person has allowed an app the scopes on
// the consent screen (ADR-026 §5). It checks no permission: the caller does.
type CheckConsentUsecase struct{ deps CheckConsentDeps }

type CheckConsentDeps struct {
	ConsentRepository domain.ConsentRepository
}

type CheckConsentInput struct {
	AppID     string
	AccountID int64
	Scopes    []string
}

type CheckConsentOutput struct {
	Given bool // the person has allowed the app every one of the scopes
}

func NewCheckConsentUsecase(deps CheckConsentDeps) *CheckConsentUsecase {
	return &CheckConsentUsecase{deps: deps}
}

// Run is not Given for a scope that is not a scope name: nobody could have allowed it.
func (u *CheckConsentUsecase) Run(ctx context.Context, in CheckConsentInput) (_ CheckConsentOutput, err error) {
	defer derrors.Wrap(&err, "client.CheckConsentUsecase.Run")
	id, scopes, err := consentValues(in.AppID, in.AccountID, in.Scopes)
	if err != nil {
		return CheckConsentOutput{}, nil
	}
	consent, err := u.deps.ConsentRepository.Find(ctx, id)
	if err != nil {
		return CheckConsentOutput{}, err
	}
	return CheckConsentOutput{Given: consent.Covers(scopes)}, nil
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
