package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	orgapp "github.com/IT-TEPPEN/auth/internal/organization/app"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// sessionRevoker implements account's SessionRevoker port with the session use cases.
type sessionRevoker struct {
	endAllSignInsInternalUsecase     *sessionapp.EndAllSignInsInternalUsecase
	revokeAllSessionsInternalUsecase *sessionapp.RevokeAllSessionsInternalUsecase
}

func (r sessionRevoker) EndAllSignIns(ctx context.Context, accountID int64) error {
	return r.endAllSignInsInternalUsecase.Run(ctx, sessionapp.EndAllSignInsInternalInput{AccountID: accountID})
}

func (r sessionRevoker) RevokeAll(ctx context.Context, accountID int64) (int64, error) {
	output, err := r.revokeAllSessionsInternalUsecase.Run(ctx, sessionapp.RevokeAllSessionsInternalInput{AccountID: accountID})
	return output.Revoked, err
}

// accountReader implements the AccountStatusPort of systemuser, group and client with the account use cases.
type accountReader struct {
	getAccountInternalUsecase *accountapp.GetAccountInternalUsecase
}

func (r accountReader) IsActive(ctx context.Context, accountID int64) (bool, error) {
	output, err := r.getAccountInternalUsecase.Run(ctx, accountapp.GetAccountInternalInput{AccountID: accountID})
	a := output.Account
	if err != nil || a == nil {
		return false, err
	}
	return a.IsActive(), nil
}

// subjectReader implements session's SubjectReader port with the account and organization use cases.
type subjectReader struct {
	getAccountInternalUsecase           *accountapp.GetAccountInternalUsecase
	getOrganizationNamesInternalUsecase *orgapp.GetOrganizationNamesInternalUsecase
}

func (r subjectReader) Subject(ctx context.Context, id sessiondomain.AccountID) (*sessiondomain.Subject, error) {
	output, err := r.getAccountInternalUsecase.Run(ctx, accountapp.GetAccountInternalInput{AccountID: id.Int64()})
	a := output.Account
	if err != nil || a == nil {
		return nil, err
	}
	s := &sessiondomain.Subject{
		AccountID: id, Email: a.Email().String(), EmailVerified: a.EmailVerified(), IsAdmin: a.IsAdmin(),
		Deactivated: !a.IsActive(),
	}
	p := a.Profile()
	if p == nil {
		return s, nil
	}
	s.Profile = &sessiondomain.SubjectProfile{
		EmployeeNum: p.EmployeeNum().String(), LastName: p.LastName().String(), FirstName: p.FirstName().String(),
	}
	if phs := p.PhsNumber(); phs != nil {
		v := phs.String()
		s.Profile.PhsNumber = &v
	}
	if orgID := p.OrganizationID(); orgID != nil {
		output, err := r.getOrganizationNamesInternalUsecase.Run(ctx, orgapp.GetOrganizationNamesInternalInput{OrganizationID: orgID.Int64()})
		if err != nil {
			return nil, err
		}
		o := &sessiondomain.Organization{ID: orgID.Int64()}
		if names := output.Names; names != nil {
			o.Name, o.FullName = names.Name, names.FullName
		}
		s.Organization = o
	}
	return s, nil
}
