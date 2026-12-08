package main

import (
	"context"
	"errors"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	systemuserapp "github.com/IT-TEPPEN/auth/internal/systemuser/app"
	systemuserdomain "github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// systemUserDirectory implements session's SystemUserDirectory port with the system user use cases.
type systemUserDirectory struct{ systemUsers *systemuserapp.Service }

func (d systemUserDirectory) ByAccessKey(ctx context.Context, accessKey string) (*sessiondomain.SystemSubject, error) {
	u, err := d.systemUsers.Authenticate(ctx, accessKey)
	if errors.Is(err, systemuserdomain.ErrInvalidAccessKey) {
		return nil, sessionapp.ErrInvalidAccessKey
	}
	if err != nil {
		return nil, err
	}
	return systemSubject(u)
}

func (d systemUserDirectory) ByID(ctx context.Context, id sessiondomain.SystemUserID) (*sessiondomain.SystemSubject, error) {
	detail, err := d.systemUsers.Get(ctx, id.String())
	if errors.Is(err, systemuserapp.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return systemSubject(detail.SystemUser)
}

func systemSubject(u *systemuserdomain.SystemUser) (*sessiondomain.SystemSubject, error) {
	id, err := sessiondomain.NewSystemUserID(u.ID().String())
	if err != nil {
		return nil, err
	}
	urls := make([]string, 0)
	for _, url := range u.ApplicationURLs() {
		urls = append(urls, url.String())
	}
	return &sessiondomain.SystemSubject{
		ID: id, Name: u.Name().String(), OwnerID: u.Owner().Int64(),
		Active: u.IsActive(), Deleted: u.IsDeleted(), ApplicationURLs: urls,
	}, nil
}

// managedSystemUsers implements account's SystemUsers port with the system user use cases.
// systemUsers is set after both services exist, because each one uses the other.
type managedSystemUsers struct{ systemUsers *systemuserapp.Service }

func (m *managedSystemUsers) SolelyManaged(ctx context.Context, accountID int64) ([]accountapp.SystemUserRef, error) {
	users, err := m.systemUsers.SolelyManaged(ctx, accountID)
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.SystemUserRef, len(users))
	for i, u := range users {
		refs[i] = accountapp.SystemUserRef{ID: u.ID().String(), Name: u.Name().String(), Active: u.IsActive()}
	}
	return refs, nil
}

// The methods act as an admin: only admins deactivate and delete users, and the system user's managers
// may all be leaving.
func (m *managedSystemUsers) Deactivate(ctx context.Context, actorID int64, id string) error {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return err
	}
	_, err = m.systemUsers.SetActive(ctx, admin, id, false)
	return err
}

func (m *managedSystemUsers) Delete(ctx context.Context, actorID int64, id string) error {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return err
	}
	return m.systemUsers.DeleteWithAccessKeys(ctx, admin, id)
}

func (m *managedSystemUsers) RemoveManager(ctx context.Context, actorID, accountID int64) ([]string, error) {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return nil, err
	}
	return m.systemUsers.RemoveManagerEverywhere(ctx, admin, accountID)
}
