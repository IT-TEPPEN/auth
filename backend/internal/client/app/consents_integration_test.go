//go:build integration

package app_test

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/infra"
)

// own are scopes of the auth app's API.
func own(names ...string) []app.APIScope { return scopesOfAPI(domain.SelfAPIID.String(), names...) }

func scopesOfAPI(api string, names ...string) []app.APIScope {
	var scopes []app.APIScope
	for _, name := range names {
		scopes = append(scopes, app.APIScope{APIID: api, Scope: name})
	}
	return scopes
}

func scopeNamesIn(details any) string {
	var names []string
	for _, s := range details.([]map[string]any) {
		names = append(names, s["scope"].(string))
	}
	return strings.Join(names, " ")
}

// Two first consents at once keep both: the second waits for the first and adds to it. An app no
// administrator approved may sign in only the people who allowed it.
func TestConsentsAddUp(t *testing.T) {
	f := newAPIs(t)
	appID := f.newApp(t, "在庫")
	consents := infra.NewPostgresConsentRepository(f.db, f.events)
	give := app.NewGiveConsentInternalUsecase(app.GiveConsentInternalDeps{ConsentRepository: consents})
	check := app.NewCheckSignInAllowedInternalUsecase(app.CheckSignInAllowedInternalDeps{AppRepository: f.apps, ConsentRepository: consents})
	given := func(scopes ...string) bool {
		t.Helper()
		out, err := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 9, Scopes: own(scopes...)})
		if err != nil {
			t.Fatal(err)
		}
		return out.Allowed
	}
	if given("openid") || !given() {
		t.Fatal("nothing is allowed before the consent")
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, scopes := range [][]string{{"openid", "profile"}, {"openid", "email"}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = give.Run(context.Background(), app.GiveConsentInternalInput{AppID: appID, AccountID: 9, Scopes: own(scopes...)})
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	if !given("email", "openid", "profile") || given("openid", "sites:read") {
		t.Error("the consents did not add up")
	}
	if out, _ := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 10, Scopes: own("openid")}); out.Allowed {
		t.Error("another person's consent")
	}
	if out, _ := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 9, Scopes: own("Not A Scope")}); out.Allowed {
		t.Error("a scope nobody could allow")
	}
	if out, _ := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: "app-unknown", AccountID: 9, Scopes: own("openid")}); out.Allowed {
		t.Error("an app that does not exist")
	}

	var recorded []string
	for _, e := range f.events.events {
		if e.Action == "apps:consent" {
			recorded = append(recorded, scopeNamesIn(e.Details["added_scopes"]))
		}
	}
	if len(recorded) != 2 || !(recorded[0] == "openid profile" && recorded[1] == "email" || recorded[0] == "email openid" && recorded[1] == "profile") {
		t.Errorf("recorded = %v", recorded)
	}
}

// Two APIs may have scopes of the same name: allowing an app one's does not allow it the other's.
func TestConsentsAreForOneAPIsScopes(t *testing.T) {
	f := newAPIs(t)
	appID := f.newApp(t, "勤怠")
	apiOf := func(name string) string {
		t.Helper()
		api, err := f.register(apiOwner, f.newApp(t, name), app.RegisterAPIInput{Name: name, Scopes: []app.ScopeInput{{Name: "items:read"}}})
		if err != nil {
			t.Fatal(err)
		}
		return api.ID().String()
	}
	expenses, stock := apiOf("経費"), apiOf("在庫")
	consents := infra.NewPostgresConsentRepository(f.db, f.events)
	give := func(scopes []app.APIScope) {
		t.Helper()
		err := app.NewGiveConsentInternalUsecase(app.GiveConsentInternalDeps{ConsentRepository: consents}).
			Run(context.Background(), app.GiveConsentInternalInput{AppID: appID, AccountID: 9, Scopes: scopes})
		if err != nil {
			t.Fatal(err)
		}
	}
	allowed := func(scopes []app.APIScope) bool {
		t.Helper()
		out, err := app.NewCheckSignInAllowedInternalUsecase(app.CheckSignInAllowedInternalDeps{AppRepository: f.apps, ConsentRepository: consents}).
			Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 9, Scopes: scopes})
		if err != nil {
			t.Fatal(err)
		}
		return out.Allowed
	}
	list := func() []app.AppConsent {
		t.Helper()
		out, err := app.NewListConsentsInternalUsecase(app.ListConsentsInternalDeps{ConsentRepository: consents}).
			Run(context.Background(), app.ListConsentsInternalInput{AccountID: 9})
		if err != nil {
			t.Fatal(err)
		}
		return out.Consents
	}

	give(scopesOfAPI(expenses, "items:read"))
	if !allowed(scopesOfAPI(expenses, "items:read")) || allowed(scopesOfAPI(stock, "items:read")) || allowed(own("items:read")) {
		t.Error("only the expenses API's scope was allowed")
	}
	give(append(own("openid"), scopesOfAPI(stock, "items:read")...))
	all := append(append(own("openid"), scopesOfAPI(expenses, "items:read")...), scopesOfAPI(stock, "items:read")...)
	if got := list(); !allowed(all) || len(got) != 1 || len(got[0].Scopes) != len(all) {
		t.Errorf("consents = %+v", got)
	}
	last := f.events.events[len(f.events.events)-1]
	if added := last.Details["added_scopes"].([]map[string]any); len(added) != 2 || len(last.Details["scopes"].([]map[string]any)) != 3 ||
		!slices.ContainsFunc(added, func(s map[string]any) bool { return s["api_id"] == stock && s["scope"] == "items:read" }) {
		t.Errorf("recorded = %+v", last)
	}

	err := app.NewRevokeConsentInternalUsecase(app.RevokeConsentInternalDeps{ConsentRepository: consents}).
		Run(context.Background(), app.RevokeConsentInternalInput{AppID: appID, AccountID: 9})
	if err != nil {
		t.Fatal(err)
	}
	give(own("openid"))
	if allowed(scopesOfAPI(expenses, "items:read")) || allowed(scopesOfAPI(stock, "items:read")) {
		t.Error("allowed again with what was taken back")
	}
}
