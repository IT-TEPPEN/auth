package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListSolelyOwnedAppsUsecase: before deactivating or deleting a user, the account context asks which
// apps would be left without an active owner (ADR-026 §1): those the account owns and that have no
// other owner whose account is active. It checks no permission: the caller does.
type ListSolelyOwnedAppsUsecase struct{ deps ListSolelyOwnedAppsDeps }

type ListSolelyOwnedAppsDeps struct {
	AppRepository     domain.AppRepository
	AccountStatusPort port.AccountStatusPort
}

type ListSolelyOwnedAppsInput struct {
	AccountID int64 // of the user being deactivated or deleted
}

type ListSolelyOwnedAppsOutput struct {
	Apps []*domain.App // oldest first
}

func NewListSolelyOwnedAppsUsecase(deps ListSolelyOwnedAppsDeps) *ListSolelyOwnedAppsUsecase {
	return &ListSolelyOwnedAppsUsecase{deps: deps}
}

func (u *ListSolelyOwnedAppsUsecase) Run(ctx context.Context, in ListSolelyOwnedAppsInput) (_ ListSolelyOwnedAppsOutput, err error) {
	defer derrors.Wrap(&err, "client.ListSolelyOwnedAppsUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return ListSolelyOwnedAppsOutput{}, nil
	}
	owned, err := u.deps.AppRepository.ListOwnedBy(ctx, account)
	if err != nil {
		return ListSolelyOwnedAppsOutput{}, err
	}
	var solelyOwned []*domain.App
	for _, app := range owned {
		otherActiveOwner := false
		for _, owner := range app.Owners() {
			// The account itself is left out: its state is what the caller is about to change.
			if owner == account {
				continue
			}
			if otherActiveOwner, err = u.deps.AccountStatusPort.IsActive(ctx, owner.Int64()); err != nil {
				return ListSolelyOwnedAppsOutput{}, err
			}
			if otherActiveOwner {
				break
			}
		}
		if !otherActiveOwner {
			solelyOwned = append(solelyOwned, app)
		}
	}
	return ListSolelyOwnedAppsOutput{Apps: solelyOwned}, nil
}
