package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListSolelyOwnedAppsInternalUsecase: before deactivating or deleting a user, the account context asks
// which apps would be left without an active owner (ADR-026 §1): those the account owns and that have
// no other owner whose account is active.
type ListSolelyOwnedAppsInternalUsecase struct {
	deps ListSolelyOwnedAppsInternalDeps
}

type ListSolelyOwnedAppsInternalDeps struct {
	AppRepository     domain.AppRepository
	AccountStatusPort port.AccountStatusPort
}

type ListSolelyOwnedAppsInternalInput struct {
	AccountID int64 // of the user being deactivated or deleted
}

type ListSolelyOwnedAppsInternalOutput struct {
	Apps []*domain.App // oldest first
}

func NewListSolelyOwnedAppsInternalUsecase(deps ListSolelyOwnedAppsInternalDeps) *ListSolelyOwnedAppsInternalUsecase {
	return &ListSolelyOwnedAppsInternalUsecase{deps: deps}
}

func (u *ListSolelyOwnedAppsInternalUsecase) Run(ctx context.Context, in ListSolelyOwnedAppsInternalInput) (_ ListSolelyOwnedAppsInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.ListSolelyOwnedAppsInternalUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return ListSolelyOwnedAppsInternalOutput{}, nil
	}
	owned, err := u.deps.AppRepository.ListOwnedBy(ctx, account)
	if err != nil {
		return ListSolelyOwnedAppsInternalOutput{}, err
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
				return ListSolelyOwnedAppsInternalOutput{}, err
			}
			if otherActiveOwner {
				break
			}
		}
		if !otherActiveOwner {
			solelyOwned = append(solelyOwned, app)
		}
	}
	return ListSolelyOwnedAppsInternalOutput{Apps: solelyOwned}, nil
}
