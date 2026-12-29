package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	systemuserapp "github.com/IT-TEPPEN/auth/internal/systemuser/app"
)

// standardAccessTokenLifetime is ACCESS_TOKEN_LIMIT, cut to what a standard-format token may have.
func standardAccessTokenLifetime(limit time.Duration) (sessiondomain.AccessTokenLifetime, error) {
	return sessiondomain.NewAccessTokenLifetime(min(limit, sessiondomain.MaxAccessTokenLifetime))
}

// tokenAssertions implements session's TokenAssertionPort with the client use cases.
type tokenAssertions struct {
	checkTokenAssertionInternalUsecase *clientapp.CheckTokenAssertionInternalUsecase
}

func (a tokenAssertions) Check(ctx context.Context, assertion string) (sessionapp.TokenAssertion, error) {
	output, err := a.checkTokenAssertionInternalUsecase.Run(ctx, clientapp.CheckTokenAssertionInternalInput{Assertion: assertion})
	if errors.Is(err, clientapp.ErrInvalidClientAssertion) {
		return sessionapp.TokenAssertion{}, fmt.Errorf("%w: %v", sessionapp.ErrInvalidAssertion, err)
	}
	if err != nil {
		return sessionapp.TokenAssertion{}, err
	}
	client, err := sessiondomain.NewClientID(output.App.ID().String())
	return sessionapp.TokenAssertion{App: client, Subject: output.Subject}, err
}

// registeredAPIs implements session's APIPort with the client use cases.
type registeredAPIs struct {
	findAPIInternalUsecase        *clientapp.FindAPIInternalUsecase
	describeScopesInternalUsecase *clientapp.DescribeScopesInternalUsecase
}

func (r registeredAPIs) IDOf(ctx context.Context, identifier string) (string, error) {
	output, err := r.findAPIInternalUsecase.Run(ctx, clientapp.FindAPIInternalInput{Identifier: identifier})
	if err != nil || output.API == nil {
		return "", err
	}
	return output.API.ID().String(), nil
}

func (r registeredAPIs) Describe(ctx context.Context, scopes sessiondomain.APIScopes) ([]sessionapp.DescribedAPI, error) {
	output, err := r.describeScopesInternalUsecase.Run(ctx, clientapp.DescribeScopesInternalInput{Scopes: otherScopes(scopes)})
	if err != nil {
		return nil, err
	}
	apis := make([]sessionapp.DescribedAPI, len(output.APIs))
	for i, a := range output.APIs {
		apis[i] = sessionapp.DescribedAPI{ID: a.APIID, Name: a.Name}
		for _, s := range a.Scopes {
			apis[i].Scopes = append(apis[i].Scopes, sessionapp.DescribedScope{Name: s.Name, Description: s.Description})
		}
	}
	return apis, nil
}

// tokenSystemUsers implements session's SystemUserPort with the systemuser use cases.
type tokenSystemUsers struct {
	findSystemUserInternalUsecase *systemuserapp.FindSystemUserInternalUsecase
	describeSystemUsersUsecase    *systemuserapp.DescribeSystemUsersUsecase
}

func (r tokenSystemUsers) Find(ctx context.Context, id string) (*sessionapp.SystemUser, error) {
	found, err := r.findSystemUserInternalUsecase.Run(ctx, systemuserapp.FindSystemUserInternalInput{SystemUserID: id})
	if errors.Is(err, systemuserapp.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	systemUser := found.SystemUser
	input := systemuserapp.SystemUserInput{SystemUserID: systemUser.ID().String(), AppID: systemUser.App().String()}
	for _, scope := range systemUser.Scopes() {
		input.Scopes = append(input.Scopes, systemuserapp.ScopeInput{APIID: scope.API(), Scope: scope.Name()})
	}
	described, err := r.describeSystemUsersUsecase.Run(ctx, systemuserapp.DescribeSystemUsersInput{SystemUsers: []systemuserapp.SystemUserInput{input}})
	if err != nil {
		return nil, err
	}
	scopes := map[string][]string{}
	for _, scope := range described.Descriptions[input.SystemUserID].Scopes {
		if scope.InEffect {
			scopes[scope.APIID] = append(scopes[scope.APIID], scope.Scope)
		}
	}
	return &sessionapp.SystemUser{
		App: systemUser.App().String(), Active: systemUser.IsActive() && !systemUser.IsDeleted(), Scopes: scopes,
	}, nil
}
