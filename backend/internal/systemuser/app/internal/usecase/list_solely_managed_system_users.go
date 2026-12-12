package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ListSolelyManagedSystemUsersUsecase: before deactivating or deleting a user, the account context
// asks which system users (not deleted) would be left without an active manager (ADR-013): those the
// account manages and that have no other manager whose account is active.
type ListSolelyManagedSystemUsersUsecase struct {
	deps ListSolelyManagedSystemUsersDeps
}

type ListSolelyManagedSystemUsersDeps struct {
	SystemUserRepository domain.SystemUserRepository
	AccountStatusPort    port.AccountStatusPort
}

type ListSolelyManagedSystemUsersInput struct {
	AccountID int64 // of the user being deactivated or deleted
}

type ListSolelyManagedSystemUsersOutput struct {
	SystemUsers []*domain.SystemUser // ordered by ID
}

func NewListSolelyManagedSystemUsersUsecase(deps ListSolelyManagedSystemUsersDeps) *ListSolelyManagedSystemUsersUsecase {
	return &ListSolelyManagedSystemUsersUsecase{deps: deps}
}

func (u *ListSolelyManagedSystemUsersUsecase) Run(ctx context.Context, input ListSolelyManagedSystemUsersInput) (_ ListSolelyManagedSystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ListSolelyManagedSystemUsersUsecase.Run")
	account, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return ListSolelyManagedSystemUsersOutput{}, nil
	}
	managed, err := u.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return ListSolelyManagedSystemUsersOutput{}, err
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
				return ListSolelyManagedSystemUsersOutput{}, err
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
	return ListSolelyManagedSystemUsersOutput{SystemUsers: solelyManaged}, nil
}
