package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// DeleteUserUsecase: an admin removes a user for good (ADR-013 3). The row and the ID stay; the
// email and the employee number are kept as a record but are free for a new account. Like
// deactivating, it revokes every session, in the same transaction (ADR-023). Deleting a deleted user
// changes nothing.
//
// The user stops managing system users. Deleting the only active manager of system users is refused
// with *UnmanagedSystemUsersError, unless Force: then those system users are deleted too, with their
// access keys (ADR-013 6).
type DeleteUserUsecase struct{ deps DeleteUserDeps }

type DeleteUserDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
	SessionRevokerPort        port.SessionRevokerPort
	ManagedSystemUsersPort    port.ManagedSystemUsersPort
	PasswordHasherPort        port.PasswordHasherPort
	// AdminEmail (APP_ADMIN_EMAIL) is the startup admin, who stays.
	AdminEmail string
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type DeleteUserInput struct {
	Actor  principal.Principal
	UserID int64
	Force  bool
}

type DeleteUserOutput struct {
	User User
}

func NewDeleteUserUsecase(deps DeleteUserDeps) *DeleteUserUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteUserUsecase{deps: deps}
}

func (u *DeleteUserUsecase) Run(ctx context.Context, input DeleteUserInput) (_ DeleteUserOutput, err error) {
	defer derrors.Wrap(&err, "account.DeleteUserUsecase.Run")
	if !input.Actor.IsAdmin() {
		return DeleteUserOutput{}, audit.Deny(ErrNotAllowedDelete, actionDelete, userTargetID64(input.UserID))
	}
	if input.UserID == input.Actor.AccountID() {
		return DeleteUserOutput{}, ErrCantDeleteSelf
	}
	by, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return DeleteUserOutput{}, err
	}
	id, err := userID(input.UserID)
	if err != nil {
		return DeleteUserOutput{}, err
	}
	var account *domain.Account
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		account = a
		if err := checkUser(a); err != nil {
			return err
		}
		if isStartupAdmin(a, u.deps.AdminEmail) {
			return ErrCantDeleteAdmin
		}
		if a.IsDeleted() {
			return nil
		}
		deleted, err := u.deleteSolelyManaged(ctx, by, id, input.Force)
		if err != nil {
			return err
		}
		unusable, err := unusablePassword(ctx, u.deps.PasswordHasherPort)
		if err != nil {
			return err
		}
		revoked, err := u.deps.SessionRevokerPort.RevokeAll(ctx, id.Int64())
		if err != nil {
			return err
		}
		return a.Delete(by, u.deps.Now(), unusable, revoked, deleted)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return DeleteUserOutput{}, ErrUserNotFound
	}
	if err != nil {
		return DeleteUserOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, account)
	if err != nil {
		return DeleteUserOutput{}, err
	}
	return DeleteUserOutput{User: user}, nil
}

// deleteSolelyManaged deletes the system users that only the user manages, if force, and returns
// their IDs; then it removes the user from the managers of the others.
func (u *DeleteUserUsecase) deleteSolelyManaged(ctx context.Context, by, user domain.ID, force bool) ([]string, error) {
	refs, err := u.deps.ManagedSystemUsersPort.SolelyManaged(ctx, user.Int64())
	if err != nil {
		return nil, err
	}
	if len(refs) > 0 && !force {
		return nil, &UnmanagedSystemUsersError{SystemUsers: refs}
	}
	deleted := make([]string, 0, len(refs))
	for _, r := range refs {
		if err := u.deps.ManagedSystemUsersPort.Delete(ctx, by.Int64(), r.ID); err != nil {
			return nil, err
		}
		deleted = append(deleted, r.ID)
	}
	if _, err := u.deps.ManagedSystemUsersPort.RemoveManager(ctx, by.Int64(), user.Int64()); err != nil {
		return nil, err
	}
	return deleted, nil
}
