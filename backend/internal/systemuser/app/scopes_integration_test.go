//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

func scopeInputs(scopes ...app.APIScope) *[]app.ScopeInput {
	out := make([]app.ScopeInput, len(scopes))
	for i, scope := range scopes {
		out[i] = app.ScopeInput{APIID: scope.APIID, Scope: scope.Scope}
	}
	return &out
}

// described is the scopes of the system user as its answer gives them: "API name scope in effect".
func described(t *testing.T, usecases *systemUserUsecases, systemUser *domain.SystemUser) string {
	t.Helper()
	input := app.SystemUserInput{SystemUserID: systemUser.ID().String(), AppID: systemUser.App().String()}
	for _, scope := range systemUser.Scopes() {
		input.Scopes = append(input.Scopes, app.ScopeInput{APIID: scope.API(), Scope: scope.Name()})
	}
	output, err := usecases.DescribeSystemUsersUsecase.Run(context.Background(), app.DescribeSystemUsersInput{SystemUsers: []app.SystemUserInput{input}})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprint(output.Descriptions[input.SystemUserID])
}

// A system user gets the scopes its app may use for system users (ADR-026 §8). One the app may no
// longer use stays, not in effect.
func TestScopesAreThoseTheAppMayUse(t *testing.T) {
	ctx := context.Background()
	usecases, _, log, _, apis := newUsecasesWithAccounts(t)
	id := create(t, usecases, "batch").ID().String()

	assignable, err := usecases.ListAssignableScopesUsecase.Run(ctx, app.ListAssignableScopesInput{Actor: owner, SystemUserID: id})
	if err != nil || fmt.Sprint(assignable.Scopes) != fmt.Sprint([]app.APIScope{wikiRead, wikiWrite}) {
		t.Fatalf("assignable = %v, %v", assignable.Scopes, err)
	}
	changed, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 1, Scopes: scopeInputs(wikiWrite, wikiRead)})
	if err != nil || changed.SystemUser.Version() != 2 {
		t.Fatalf("given: %v", err)
	}
	if got := described(t, usecases, get(t, usecases, id)); got != "{経費精算 [{api-wiki 社内 Wiki pages:read true} {api-wiki 社内 Wiki pages:write true}]}" {
		t.Errorf("stored = %s", got)
	}

	other := app.APIScope{APIID: "api-wiki", Scope: "pages:admin"}
	if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 2, Scopes: scopeInputs(wikiRead, other)}); !errors.Is(err, domain.ErrScopeNotAssignable) {
		t.Errorf("a scope the app may not use: %v", err)
	}
	if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 2, Scopes: scopeInputs(app.APIScope{APIID: "api-wiki"})}); !errors.Is(err, domain.ErrScopeNotAssignable) {
		t.Errorf("a scope without a name: %v", err)
	}

	apis.revoke("app-a", wikiWrite)
	if got := described(t, usecases, get(t, usecases, id)); got != "{経費精算 [{api-wiki 社内 Wiki pages:read true} {api-wiki 社内 Wiki pages:write false}]}" {
		t.Errorf("after the grant is revoked = %s", got)
	}
	// Saving the scopes as they are keeps the one not in effect.
	if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 2, Scopes: scopeInputs(wikiRead, wikiWrite)}); err != nil {
		t.Errorf("kept: %v", err)
	}
	if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 2, Scopes: scopeInputs()}); err != nil {
		t.Errorf("taken away: %v", err)
	}
	if got := described(t, usecases, get(t, usecases, id)); got != "{経費精算 []}" {
		t.Errorf("none = %s", got)
	}

	want := "user/7 system_users:create system_users/" + id + " success\n" +
		"user/7 system_users:update system_users/" + id + " success\n" +
		"user/7 system_users:update system_users/" + id + " success"
	if got := log.Summary(); got != want {
		t.Errorf("audit log =\n%s", got)
	}
	details := log.Details()
	if want := "map[after:map[scopes:[map[api_id:api-wiki scope:pages:read] map[api_id:api-wiki scope:pages:write]]] before:map[scopes:[]]]"; !strings.Contains(details, want) {
		t.Errorf("details =\n%s", details)
	}
}

// Admins, managers and the owners of the app read a system user; others are refused, which the HTTP
// layer records.
func TestOnlyManagersAndOwnersRead(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	ofA := create(t, usecases, "a").ID().String()
	created, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, AppID: "app-b", Name: "b"})
	if err != nil {
		t.Fatal(err)
	}
	ofB := created.SystemUser.ID().String()
	stranger := principaltest.User(10, false)

	for _, tc := range []struct {
		name  string
		actor string
		reads bool
		lists string
	}{
		{"the manager", "owner", true, "[a b]"},
		{"an owner of app-b only", "other", false, "[b]"},
		{"an admin", "admin", true, "[a b]"},
		{"someone else", "stranger", false, "[]"},
	} {
		actor := map[string]principal.Principal{"owner": owner, "other": other, "admin": admin, "stranger": stranger}[tc.actor]
		_, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: actor, SystemUserID: ofA})
		if tc.reads != (err == nil) {
			t.Errorf("%s reads a system user of app-a: %v", tc.name, err)
		}
		if !tc.reads {
			d := new(audit.Denial)
			if !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedRead) || d.Action != "system_users:read" || d.Target.ID != ofA {
				t.Errorf("%s: denial = %+v (%v)", tc.name, d, err)
			}
			if _, err := usecases.ListAssignableScopesUsecase.Run(ctx, app.ListAssignableScopesInput{Actor: actor, SystemUserID: ofA}); !errors.Is(err, app.ErrNotAllowedRead) {
				t.Errorf("%s reads the assignable scopes: %v", tc.name, err)
			}
		}
		listed, err := usecases.ListSystemUsersUsecase.Run(ctx, app.ListSystemUsersInput{Actor: actor, Active: domain.Both.String(), Deleted: domain.No.String()})
		if err != nil || fmt.Sprint(slices.Sorted(slices.Values(names(listed.SystemUsers)))) != tc.lists {
			t.Errorf("%s lists %v (%v), want %s", tc.name, names(listed.SystemUsers), err, tc.lists)
		}
	}
	if _, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: other, SystemUserID: ofB}); err != nil {
		t.Errorf("an owner of app-b reads its system user: %v", err)
	}
	// A manager who does not own the app reads it.
	if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: ofA, AccountID: other.AccountID()}); err != nil {
		t.Fatal(err)
	}
	if _, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: other, SystemUserID: ofA}); err != nil {
		t.Errorf("a manager: %v", err)
	}
}
