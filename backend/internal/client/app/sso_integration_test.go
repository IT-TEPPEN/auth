//go:build integration

package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

type ssoFixture struct {
	*apisFixture
	settings *infra.PostgresSSOSettingsRepository
	// schemes are what the server allows; HTTPSOnly unless a test allows http.
	schemes domain.Schemes
}

func newSSO(t *testing.T) *ssoFixture {
	t.Helper()
	f := &ssoFixture{apisFixture: newAPIs(t), schemes: domain.HTTPSOnly}
	f.settings = infra.NewPostgresSSOSettingsRepository(f.db, f.events)
	return f
}

func (f *ssoFixture) clock() time.Time { return f.now }

func (f *ssoFixture) create(actor principal.Principal, appID string, in domain.SSOInput) (*domain.SSOSettings, error) {
	out, err := app.NewCreateSSOUsecase(app.CreateSSODeps{SSOSettingsRepository: f.settings, AppRepository: f.apps, Schemes: f.schemes, Now: f.clock}).
		Run(context.Background(), app.CreateSSOInput{Actor: actor, AppID: appID, SSO: in})
	return out.SSOSettings, err
}

func (f *ssoFixture) get(actor principal.Principal, appID string) (*domain.SSOSettings, error) {
	out, err := app.NewGetSSOUsecase(app.GetSSODeps{SSOSettingsRepository: f.settings, AppRepository: f.apps}).
		Run(context.Background(), app.GetSSOInput{Actor: actor, AppID: appID})
	return out.SSOSettings, err
}

func (f *ssoFixture) change(actor principal.Principal, appID string, version int64, change domain.SSOChangeInput) (*domain.SSOSettings, error) {
	out, err := app.NewChangeSSOUsecase(app.ChangeSSODeps{SSOSettingsRepository: f.settings, AppRepository: f.apps, Schemes: f.schemes, Now: f.clock}).
		Run(context.Background(), app.ChangeSSOInput{Actor: actor, AppID: appID, Version: version, Change: change})
	return out.SSOSettings, err
}

var webSSO = domain.SSOInput{
	ClientType:             "confidential",
	RedirectURIs:           []string{"http://orders.example/cb", "https://orders.example/cb"},
	PostLogoutRedirectURIs: []string{"https://orders.example/"},
}

func TestOwnersSetUpSSO(t *testing.T) {
	f := newSSO(t)
	appID := f.newApp(t, "注文")
	f.events.events = nil

	created, err := f.create(apiOwner, appID, webSSO)
	if err != nil {
		t.Fatal(err)
	}
	read, err := f.get(apiOwner, appID)
	if err != nil {
		t.Fatal(err)
	}
	if read.ID().String() != appID || read.ClientType() != domain.Confidential ||
		!slices.Equal(domain.RedirectURIStrings(read.RedirectURIs()), webSSO.RedirectURIs) ||
		!slices.Equal(domain.RedirectURIStrings(read.PostLogoutRedirectURIs()), webSSO.PostLogoutRedirectURIs) ||
		read.Version() != 1 || !read.CreatedAt().Equal(f.now) || created.Version() != 1 {
		t.Errorf("read = %+v", read)
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	e := f.events.events[0]
	if e.Action != "apps:create_sso" || e.Actor != audit.UserActor(7) || e.Target.Type != "apps" || e.Target.ID != appID ||
		e.Details["client_type"] != "confidential" || !slices.Equal(e.Details["redirect_uris"].([]string), webSSO.RedirectURIs) ||
		!slices.Equal(e.Details["post_logout_redirect_uris"].([]string), webSSO.PostLogoutRedirectURIs) {
		t.Errorf("event = %+v", e)
	}

	// An administrator changes it too. A public app needs https redirect URIs.
	f.now = f.now.Add(time.Hour)
	f.events.events = nil
	public, https := "public", []string{"https://orders.example/cb"}
	changed, err := f.change(apiAdmin, appID, 1, domain.SSOChangeInput{ClientType: &public, RedirectURIs: &https})
	if err != nil {
		t.Fatal(err)
	}
	if read, _ := f.get(apiOwner, appID); read.ClientType() != domain.Public || read.Version() != 2 || !read.UpdatedAt().Equal(f.now) ||
		!slices.Equal(domain.RedirectURIStrings(read.RedirectURIs()), https) || changed.Version() != 2 {
		t.Errorf("read = %+v", read)
	}
	before, after := f.events.events[0].Details["before"].(map[string]any), f.events.events[0].Details["after"].(map[string]any)
	if len(f.events.events) != 1 || f.events.events[0].Action != "apps:update_sso" || f.events.events[0].Actor != audit.UserActor(1) ||
		before["client_type"] != "confidential" || after["client_type"] != "public" ||
		!slices.Equal(before["redirect_uris"].([]string), webSSO.RedirectURIs) || !slices.Equal(after["redirect_uris"].([]string), https) ||
		before["post_logout_redirect_uris"] != nil {
		t.Errorf("events = %+v", f.events.events)
	}

	// Nothing changes: nothing is recorded.
	f.events.events = nil
	if same, err := f.change(apiOwner, appID, 2, domain.SSOChangeInput{RedirectURIs: &https}); err != nil || same.Version() != 2 || len(f.events.events) != 0 {
		t.Errorf("no change: %v, %+v", err, f.events.events)
	}
}

func TestSSORefusals(t *testing.T) {
	f := newSSO(t)
	appID := f.newApp(t, "注文")
	if _, err := f.create(apiOwner, appID, webSSO); err != nil {
		t.Fatal(err)
	}
	other := f.newApp(t, "在庫")
	f.events.events = nil

	var denial *audit.Denial
	if _, err := f.create(apiNotOwner, other, webSSO); !errors.Is(err, app.ErrNotAllowedChangeSSO) ||
		!errors.As(err, &denial) || denial.Action != "apps:create_sso" || denial.Target.ID != other {
		t.Errorf("create, not an owner: %v", err)
	}
	if _, err := f.get(apiNotOwner, appID); !errors.Is(err, app.ErrNotAllowedReadApp) ||
		!errors.As(err, &denial) || denial.Action != "apps:read" || denial.Target.ID != appID {
		t.Errorf("get, not an owner: %v", err)
	}
	https := []string{"https://orders.example/cb2"}
	if _, err := f.change(apiNotOwner, appID, 1, domain.SSOChangeInput{RedirectURIs: &https}); !errors.Is(err, app.ErrNotAllowedChangeSSO) ||
		!errors.As(err, &denial) || denial.Action != "apps:update_sso" || denial.Target.ID != appID {
		t.Errorf("change, not an owner: %v", err)
	}
	var invalid *domain.ValidationError
	if _, err := f.create(apiNotOwner, "app-unknown1", domain.SSOInput{}); !errors.As(err, &invalid) {
		t.Errorf("an input error comes before the rest: %v", err)
	}
	for _, unknown := range []string{"app-unknown1", ""} {
		if _, err := f.create(apiOwner, unknown, webSSO); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("create %q: %v", unknown, err)
		}
		if _, err := f.get(apiOwner, unknown); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("get %q: %v", unknown, err)
		}
	}
	if _, err := f.get(apiOwner, other); !errors.Is(err, domain.ErrSSONotFound) {
		t.Errorf("get, no settings: %v", err)
	}
	if _, err := f.change(apiOwner, other, 1, domain.SSOChangeInput{RedirectURIs: &https}); !errors.Is(err, domain.ErrSSONotFound) {
		t.Errorf("change, no settings: %v", err)
	}
	if _, err := f.create(apiOwner, appID, webSSO); !errors.Is(err, domain.ErrAppHasSSO) {
		t.Errorf("a second set: %v", err)
	}
	if _, err := f.change(apiOwner, appID, 0, domain.SSOChangeInput{RedirectURIs: &https}); !errors.Is(err, domain.ErrSSOVersionConflict) {
		t.Errorf("old version: %v", err)
	}
	public := "public"
	if _, err := f.change(apiOwner, appID, 1, domain.SSOChangeInput{ClientType: &public}); !errors.Is(err, domain.ErrHTTPRedirectForPublic) {
		t.Errorf("public with an http redirect URI: %v", err)
	}
	spa := domain.SSOInput{ClientType: "public", RedirectURIs: []string{"http://stock.example/cb"}}
	if _, err := f.create(apiOwner, other, spa); !errors.Is(err, domain.ErrHTTPRedirectForPublic) {
		t.Errorf("public, http: %v", err)
	}
	if read, _ := f.get(apiOwner, appID); read.Version() != 1 || len(f.events.events) != 0 {
		t.Errorf("refusals changed something: %+v, %+v", read, f.events.events)
	}

	// Where the server allows http (development, ALLOW_HTTP_URLS), public apps may use it.
	f.schemes = domain.HTTPOrHTTPS
	if _, err := f.create(apiOwner, other, spa); err != nil {
		t.Errorf("public, http allowed: %v", err)
	}
}
