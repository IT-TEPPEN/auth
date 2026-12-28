//go:build integration

package app_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/infra"
)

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
		out, err := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 9, Scopes: scopes})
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
			errs[i] = give.Run(context.Background(), app.GiveConsentInternalInput{AppID: appID, AccountID: 9, Scopes: scopes})
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	if !given("email", "openid", "profile") || given("openid", "sites:read") {
		t.Error("the consents did not add up")
	}
	if out, _ := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 10, Scopes: []string{"openid"}}); out.Allowed {
		t.Error("another person's consent")
	}
	if out, _ := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: appID, AccountID: 9, Scopes: []string{"Not A Scope"}}); out.Allowed {
		t.Error("a scope nobody could allow")
	}
	if out, _ := check.Run(context.Background(), app.CheckSignInAllowedInternalInput{AppID: "app-unknown", AccountID: 9, Scopes: []string{"openid"}}); out.Allowed {
		t.Error("an app that does not exist")
	}

	var recorded []string
	for _, e := range f.events.events {
		if e.Action == "apps:consent" {
			recorded = append(recorded, strings.Join(e.Details["added_scopes"].([]string), " "))
		}
	}
	if len(recorded) != 2 || !(recorded[0] == "openid profile" && recorded[1] == "email" || recorded[0] == "email openid" && recorded[1] == "profile") {
		t.Errorf("recorded = %v", recorded)
	}
}
