package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ListSolelyManagedSystemUsersInternalUsecase: before deactivating or deleting a user, the account context
// asks which system users (not deleted) would be left without an active manager (ADR-013): those the
// account manages and that have no other manager whose account is active.
type ListSolelyManagedSystemUsersInternalUsecase struct {
	deps ListSolelyManagedSystemUsersInternalDeps
}

type ListSolelyManagedSystemUsersInternalDeps struct {
	SystemUserRepository domain.SystemUserRepository
	AccountStatusPort    port.AccountStatusPort
}

type ListSolelyManagedSystemUsersInternalInput struct {
	AccountID int64 // of the user being deactivated or deleted
}

type ListSolelyManagedSystemUsersInternalOutput struct {
	SystemUsers []*domain.SystemUser // oldest first
}

func NewListSolelyManagedSystemUsersInternalUsecase(deps ListSolelyManagedSystemUsersInternalDeps) *ListSolelyManagedSystemUsersInternalUsecase {
	return &ListSolelyManagedSystemUsersInternalUsecase{deps: deps}
}

func (u *ListSolelyManagedSystemUsersInternalUsecase) Run(ctx context.Context, input ListSolelyManagedSystemUsersInternalInput) (_ ListSolelyManagedSystemUsersInternalOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ListSolelyManagedSystemUsersInternalUsecase.Run")
	account, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return ListSolelyManagedSystemUsersInternalOutput{}, nil
	}
	managed, err := u.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return ListSolelyManagedSystemUsersInternalOutput{}, err
	}

	var solelyManaged []*domain.SystemUser
	for _, systemUser := range managed {
		otherActiveManager := false
		for _, manager := range systemUser.Managers() {
			// The account itself is left out: its state is what the caller is about to change.
			if manager == account {
				continue
			}
			active, err := u.deps.AccountStatusPort.IsActive(ctx, manager.Int64())
			if err != nil {
				return ListSolelyManagedSystemUsersInternalOutput{}, err
			}
			if active {
				otherActiveManager = true
				break
			}
		}
		if !otherActiveManager {
			solelyManaged = append(solelyManaged, systemUser)
		}
	}
	return ListSolelyManagedSystemUsersInternalOutput{SystemUsers: solelyManaged}, nil
}
