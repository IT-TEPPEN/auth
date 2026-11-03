package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	orgapp "github.com/IT-TEPPEN/auth/internal/organization/app"
)

// organizationDirectory implements account's OrganizationDirectory port with the organization use cases.
type organizationDirectory struct{ organizations *orgapp.Service }

func (d organizationDirectory) Exists(ctx context.Context, id int64) (bool, error) {
	return d.organizations.Exists(ctx, id)
}

func (d organizationDirectory) NamesOf(ctx context.Context, ids []int64) (map[int64]string, error) {
	return d.organizations.NamesOf(ctx, ids)
}

// memberReader implements organization's MemberReader port with the account use cases.
// accounts is set after both services exist, because each one uses the other.
type memberReader struct{ accounts *accountapp.Service }

// As in the Python version, an organization's detail lists every member, the startup admin included.
func (r *memberReader) Members(ctx context.Context, organizationID int64) ([]orgapp.Member, error) {
	users, err := r.accounts.Users(ctx, accountapp.UserQuery{OrganizationID: &organizationID, IncludeAdmin: true})
	if err != nil {
		return nil, err
	}
	members := make([]orgapp.Member, 0, len(users))
	for _, u := range users {
		p := u.Account.Profile()
		m := orgapp.Member{
			ID: u.Account.ID().Int64(), EmployeeNum: p.EmployeeNum().String(),
			LastName: p.LastName().String(), FirstName: p.FirstName().String(),
		}
		if phs := p.PhsNumber(); phs != nil {
			v := phs.String()
			m.PhsNumber = &v
		}
		members = append(members, m)
	}
	return members, nil
}
