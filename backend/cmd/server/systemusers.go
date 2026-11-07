package main

import (
	"context"
	"errors"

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
