package usecase

import (
	"context"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DescribeSystemUsersUsecase: what the answers about system users name from the client context, for
// those who read a system user but may not read its app (ADR-026: only owners and administrators
// read an app): the name of the app, and of each scope's API with whether the scope works now.
type DescribeSystemUsersUsecase struct{ deps DescribeSystemUsersDeps }

type DescribeSystemUsersDeps struct {
	AppPort port.AppPort
	APIPort port.APIPort
}

type DescribeSystemUsersInput struct {
	SystemUsers []*domain.SystemUser
}

type DescribeSystemUsersOutput struct {
	Descriptions map[domain.ID]Description
}

// Description is what a system user's answer takes from the client context.
type Description struct {
	AppName string // empty if the app is not found
	Scopes  []ScopeState
}

// ScopeState is a scope given to a system user. It is in effect while the app may use it for system users.
type ScopeState struct {
	APIID    string
	APIName  string // empty if the API is not found
	Scope    string
	InEffect bool
}

func NewDescribeSystemUsersUsecase(deps DescribeSystemUsersDeps) *DescribeSystemUsersUsecase {
	return &DescribeSystemUsersUsecase{deps: deps}
}

func (u *DescribeSystemUsersUsecase) Run(ctx context.Context, input DescribeSystemUsersInput) (_ DescribeSystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.DescribeSystemUsersUsecase.Run")
	appNames := map[domain.AppID]string{}
	assignable := map[domain.AppID][]domain.Scope{}
	var apiNames map[string]string
	descriptions := make(map[domain.ID]Description, len(input.SystemUsers))
	for _, systemUser := range input.SystemUsers {
		appID := systemUser.App()
		if _, done := appNames[appID]; !done {
			app, _, err := u.deps.AppPort.Find(ctx, appID.String())
			if err != nil {
				return DescribeSystemUsersOutput{}, err
			}
			appNames[appID] = app.Name
		}
		scopes := systemUser.Scopes()
		if _, read := assignable[appID]; len(scopes) > 0 && !read {
			apiScopes, err := u.deps.APIPort.ScopesForSystemUsers(ctx, appID.String())
			if err != nil {
				return DescribeSystemUsersOutput{}, err
			}
			assignable[appID] = toScopes(apiScopes)
		}
		if len(scopes) > 0 && apiNames == nil {
			if apiNames, err = u.deps.APIPort.Names(ctx); err != nil {
				return DescribeSystemUsersOutput{}, err
			}
		}
		states := make([]ScopeState, len(scopes))
		for i, scope := range scopes {
			states[i] = ScopeState{
				APIID: scope.API(), APIName: apiNames[scope.API()], Scope: scope.Name(),
				InEffect: slices.Contains(assignable[appID], scope),
			}
		}
		descriptions[systemUser.ID()] = Description{AppName: appNames[appID], Scopes: states}
	}
	return DescribeSystemUsersOutput{Descriptions: descriptions}, nil
}
