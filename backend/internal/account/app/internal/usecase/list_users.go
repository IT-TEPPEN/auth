package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListUsersUsecase lists the accounts that have a profile (GET /api/users, the members of an
// organization).
type ListUsersUsecase struct{ deps ListUsersDeps }

type ListUsersDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
	// AdminEmail (APP_ADMIN_EMAIL) is the startup admin, left out unless IncludeAdmin.
	AdminEmail string
}

// ListUsersInput filters users. Empty fields do not filter.
type ListUsersInput struct {
	IDs            []int64
	Email          *string
	OrganizationID *int64
	OnlyUnassigned bool
	// Status is "active" (the default when empty), "deactivated" or "deleted" (ADR-013).
	Status       string
	IncludeAdmin bool
}

type ListUsersOutput struct {
	Users []User
}

func NewListUsersUsecase(deps ListUsersDeps) *ListUsersUsecase {
	return &ListUsersUsecase{deps: deps}
}

func (u *ListUsersUsecase) Run(ctx context.Context, input ListUsersInput) (_ ListUsersOutput, err error) {
	defer derrors.Wrap(&err, "account.ListUsersUsecase.Run")
	status := domain.StatusActive
	if input.Status != "" {
		if status, err = domain.ParseAccountStatus(input.Status); err != nil {
			return ListUsersOutput{}, ErrInvalidAccountStatus
		}
	}
	filter := domain.UserFilter{Email: input.Email, OnlyUnassigned: input.OnlyUnassigned, Status: &status}
	for _, raw := range input.IDs {
		if id, err := domain.NewID(raw); err == nil {
			filter.IDs = append(filter.IDs, id)
		}
	}
	if len(input.IDs) > 0 && len(filter.IDs) == 0 {
		return ListUsersOutput{Users: []User{}}, nil // only invalid IDs: nothing matches
	}
	if input.OrganizationID != nil {
		org, err := domain.NewOrganizationID(*input.OrganizationID)
		if err != nil {
			return ListUsersOutput{Users: []User{}}, nil
		}
		filter.OrganizationID = &org
	}
	if !input.IncludeAdmin && u.deps.AdminEmail != "" {
		filter.ExcludeEmail = &u.deps.AdminEmail
	}
	accounts, err := u.deps.AccountRepository.List(ctx, filter)
	if err != nil {
		return ListUsersOutput{}, err
	}
	users, err := usersOf(ctx, u.deps.OrganizationDirectoryPort, accounts)
	if err != nil {
		return ListUsersOutput{}, err
	}
	return ListUsersOutput{Users: users}, nil
}
