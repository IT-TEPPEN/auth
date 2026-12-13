// Package usecase holds the account use cases: domain rules with persistence and notifications.
// Issuing tokens belongs to the session context.
package usecase

import (
	"context"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
)

// User is an account with a profile, plus the name of its organization (from the organization context).
type User struct {
	Account          *domain.Account
	OrganizationName *string
}

// ProfileInput is a profile as sent by the user (missing values are nil).
type ProfileInput = domain.ProfileInput

// userID turns a user ID from the request into an account ID; an invalid one is ErrUserNotFound.
func userID(id int64) (domain.ID, error) {
	accountID, err := domain.NewID(id)
	if err != nil {
		return domain.ID{}, ErrUserNotFound
	}
	return accountID, nil
}

// checkUser fails unless the account has a profile.
func checkUser(a *domain.Account) error {
	if a.Profile() == nil {
		return ErrUserNotFound
	}
	return nil
}

// checkChangeable is checkUser for admin changes, which a deleted account does not take.
func checkChangeable(a *domain.Account) error {
	if err := checkUser(a); err != nil {
		return err
	}
	if a.IsDeleted() {
		return ErrUserDeleted
	}
	return nil
}

func userOf(ctx context.Context, organizations port.OrganizationDirectoryPort, a *domain.Account) (User, error) {
	users, err := usersOf(ctx, organizations, []*domain.Account{a})
	if err != nil {
		return User{}, err
	}
	return users[0], nil
}

func usersOf(ctx context.Context, organizations port.OrganizationDirectoryPort, accounts []*domain.Account) ([]User, error) {
	var ids []int64
	for _, a := range accounts {
		if org := a.Profile().OrganizationID(); org != nil {
			ids = append(ids, org.Int64())
		}
	}
	names, err := organizations.NamesOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	users := make([]User, 0, len(accounts))
	for _, a := range accounts {
		u := User{Account: a}
		if org := a.Profile().OrganizationID(); org != nil {
			if name, ok := names[org.Int64()]; ok {
				u.OrganizationName = &name
			}
		}
		users = append(users, u)
	}
	return users, nil
}

// isStartupAdmin tells the admin of APP_ADMIN_EMAIL, who always stays, so that an admin remains.
func isStartupAdmin(a *domain.Account, adminEmail string) bool {
	return adminEmail != "" && strings.EqualFold(a.Email().String(), adminEmail)
}
