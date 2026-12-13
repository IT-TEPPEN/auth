package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	auditapp "github.com/IT-TEPPEN/auth/internal/audit/app"
)

// userDirectory implements audit's UserDirectory port with the account use cases.
type userDirectory struct {
	listAccountsByIDUsecase *accountapp.ListAccountsByIDUsecase
}

func (d userDirectory) Users(ctx context.Context, ids []int64) (map[int64]auditapp.User, error) {
	output, err := d.listAccountsByIDUsecase.Run(ctx, accountapp.ListAccountsByIDInput{AccountIDs: ids})
	if err != nil {
		return nil, err
	}
	out := make(map[int64]auditapp.User, len(output.Accounts))
	for _, a := range output.Accounts {
		u := auditapp.User{Email: a.Email().String()}
		if p := a.Profile(); p != nil {
			u.Name = p.LastName().String() + " " + p.FirstName().String()
		}
		out[a.ID().Int64()] = u
	}
	return out, nil
}
