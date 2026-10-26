package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	accountdomain "github.com/IT-TEPPEN/auth/internal/account/domain"
	orgapp "github.com/IT-TEPPEN/auth/internal/organization/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// subjectReader は、session の SubjectReader ポートを、account と organization のユースケースでつなぐ。
type subjectReader struct {
	accounts      *accountapp.Service
	organizations *orgapp.Service
}

// Subject は sessionapp.SubjectReader の実装。
func (r subjectReader) Subject(ctx context.Context, id sessiondomain.AccountID) (*sessiondomain.Subject, error) {
	a, err := r.accounts.Account(ctx, accountdomain.ID(id))
	if err != nil || a == nil {
		return nil, err
	}
	s := &sessiondomain.Subject{
		AccountID: id, Email: a.Email().String(), EmailVerified: a.EmailVerified(), IsAdmin: a.IsAdmin(),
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
		names, err := r.organizations.Names(ctx, *orgID)
		if err != nil {
			return nil, err
		}
		o := &sessiondomain.Organization{ID: *orgID}
		if names != nil {
			o.Name, o.FullName = names.Name, names.FullName
		}
		s.Organization = o
	}
	return s, nil
}
