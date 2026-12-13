package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// SetAdminUsecase: an admin grants or revokes another user's admin flag
// (PATCH /api/users/:id/admin/:is_admin).
type SetAdminUsecase struct{ deps SetAdminDeps }

type SetAdminDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
}

type SetAdminInput struct {
	Actor  principal.Principal
	UserID int64
	Admin  bool
}

type SetAdminOutput struct {
	User User
}

func NewSetAdminUsecase(deps SetAdminDeps) *SetAdminUsecase {
	return &SetAdminUsecase{deps: deps}
}

func (u *SetAdminUsecase) Run(ctx context.Context, input SetAdminInput) (_ SetAdminOutput, err error) {
	defer derrors.Wrap(&err, "account.SetAdminUsecase.Run")
	if !input.Actor.IsAdmin() {
		return SetAdminOutput{}, audit.Deny(ErrNotAllowedSetAdmin, adminAction(input.Admin), userTargetID64(input.UserID))
	}
	if input.UserID == input.Actor.AccountID() {
		return SetAdminOutput{}, ErrCantSetOwnAdmin
	}
	by, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return SetAdminOutput{}, err
	}
	id, err := userID(input.UserID)
	if err != nil {
		return SetAdminOutput{}, err
	}
	var account *domain.Account
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		account = a
		if err := checkChangeable(a); err != nil {
			return err
		}
		return a.SetAdmin(by, input.Admin)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return SetAdminOutput{}, ErrUserNotFound
	}
	if err != nil {
		return SetAdminOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, account)
	if err != nil {
		return SetAdminOutput{}, err
	}
	return SetAdminOutput{User: user}, nil
}
