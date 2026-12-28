package app

import (
	"context"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// DescribeSystemUsersUsecase: what the answers about system users name from the client context, for
// those who read a system user but may not read its app (ADR-026: only owners and administrators
// read an app): the name of the app, and of each scope's API with whether the scope works now.
type DescribeSystemUsersUsecase struct{ deps DescribeSystemUsersDeps }

type DescribeSystemUsersDeps struct {
	AppPort AppPort
	APIPort APIPort
}

type DescribeSystemUsersInput struct {
	SystemUsers []SystemUserInput
}

type SystemUserInput struct {
	SystemUserID string
	AppID        string
	Scopes       []ScopeInput
}

type DescribeSystemUsersOutput struct {
	// Descriptions are by the ID of the system user.
	Descriptions map[string]Description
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
	appNames := map[string]string{}
	assignable := map[string][]APIScope{}
	var apiNames map[string]string
	descriptions := make(map[string]Description, len(input.SystemUsers))
	for _, systemUser := range input.SystemUsers {
		appID := systemUser.AppID
		if _, done := appNames[appID]; !done {
			app, _, err := u.deps.AppPort.Find(ctx, appID)
			if err != nil {
				return DescribeSystemUsersOutput{}, err
			}
			appNames[appID] = app.Name
		}
		if _, read := assignable[appID]; len(systemUser.Scopes) > 0 && !read {
			apiScopes, err := u.deps.APIPort.ScopesForSystemUsers(ctx, appID)
			if err != nil {
				return DescribeSystemUsersOutput{}, err
			}
			assignable[appID] = apiScopes
		}
		if len(systemUser.Scopes) > 0 && apiNames == nil {
			if apiNames, err = u.deps.APIPort.Names(ctx); err != nil {
				return DescribeSystemUsersOutput{}, err
			}
		}
		states := make([]ScopeState, len(systemUser.Scopes))
		for i, scope := range systemUser.Scopes {
			states[i] = ScopeState{
				APIID: scope.APIID, APIName: apiNames[scope.APIID], Scope: scope.Scope,
				InEffect: slices.ContainsFunc(assignable[appID], func(a APIScope) bool {
					return a.APIID == scope.APIID && a.Scope == scope.Scope
				}),
			}
		}
		descriptions[systemUser.SystemUserID] = Description{AppName: appNames[appID], Scopes: states}
	}
	return DescribeSystemUsersOutput{Descriptions: descriptions}, nil
}
