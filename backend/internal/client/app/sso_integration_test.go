//go:build integration

package app_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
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

func (f *ssoFixture) issue(actor principal.Principal, appID string, in domain.ClientSecretInput) (app.IssueClientSecretOutput, error) {
	return app.NewIssueClientSecretUsecase(app.IssueClientSecretDeps{SSOSettingsRepository: f.settings, AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.IssueClientSecretInput{Actor: actor, AppID: appID, ClientSecret: in})
}

func (f *ssoFixture) setActive(actor principal.Principal, appID, id string, active bool) error {
	_, err := app.NewSetClientSecretActiveUsecase(app.SetClientSecretActiveDeps{SSOSettingsRepository: f.settings, AppRepository: f.apps}).
		Run(context.Background(), app.SetClientSecretActiveInput{Actor: actor, AppID: appID, ClientSecretID: id, Active: active})
	return err
}

func (f *ssoFixture) remove(actor principal.Principal, appID, id string) error {
	return app.NewRemoveClientSecretUsecase(app.RemoveClientSecretDeps{SSOSettingsRepository: f.settings, AppRepository: f.apps}).
		Run(context.Background(), app.RemoveClientSecretInput{Actor: actor, AppID: appID, ClientSecretID: id})
}

func TestOwnersManageClientSecrets(t *testing.T) {
	f := newSSO(t)
	appID := f.newApp(t, "注文")
	if _, err := f.create(apiOwner, appID, webSSO); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil

	out, err := f.issue(apiOwner, appID, domain.ClientSecretInput{Name: "本番", ExpiresInDays: 365})
	if err != nil {
		t.Fatal(err)
	}
	id := out.ClientSecret.ID().String()
	if !strings.HasPrefix(out.Value, "auth_cs_") || len(out.Value) != len("auth_cs_")+40 {
		t.Errorf("value = %q", out.Value)
	}
	read, err := f.get(apiOwner, appID)
	if err != nil {
		t.Fatal(err)
	}
	secrets := read.ClientSecrets()
	sum := sha256.Sum256([]byte(out.Value))
	if len(secrets) != 1 || secrets[0].ID().String() != id || secrets[0].Hash().String() != hex.EncodeToString(sum[:]) ||
		!secrets[0].IsActive() || !secrets[0].ExpiresAt().Equal(f.now.AddDate(0, 0, 365)) || secrets[0].CreatedBy().Int64() != 7 || read.Version() != 1 {
		t.Errorf("secrets = %+v, version %d", secrets, read.Version())
	}
	var stored int
	if err := f.db.Q(context.Background()).QueryRow(context.Background(), `SELECT count(*) FROM app_sso_client_secrets WHERE hash = $1 OR name = $1`, out.Value).Scan(&stored); err != nil || stored != 0 {
		t.Errorf("the value is stored: %d, %v", stored, err)
	}

	if err := f.setActive(apiAdmin, appID, id, false); err != nil {
		t.Fatal(err)
	}
	if read, _ := f.get(apiOwner, appID); read.ClientSecrets()[0].IsActive() {
		t.Error("still active")
	}
	second, err := f.issue(apiOwner, appID, domain.ClientSecretInput{Name: "予備", ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.remove(apiOwner, appID, id); err != nil {
		t.Fatal(err)
	}
	if read, _ := f.get(apiOwner, appID); len(read.ClientSecrets()) != 1 || read.ClientSecrets()[0].ID() != second.ClientSecret.ID() {
		t.Errorf("after remove: %+v", read.ClientSecrets())
	}

	// Making the app public removes the rest, recorded with the change.
	public, https := "public", []string{"https://orders.example/cb"}
	if _, err := f.change(apiOwner, appID, 1, domain.SSOChangeInput{ClientType: &public, RedirectURIs: &https}); err != nil {
		t.Fatal(err)
	}
	if read, _ := f.get(apiOwner, appID); len(read.ClientSecrets()) != 0 {
		t.Errorf("public keeps %+v", read.ClientSecrets())
	}

	var actions []string
	for _, e := range f.events.events {
		actions = append(actions, e.Action)
		if e.Details["value"] != nil || e.Details["hash"] != nil {
			t.Errorf("%s records the value: %+v", e.Action, e.Details)
		}
	}
	want := []string{"apps:issue_client_secret", "apps:disable_client_secret", "apps:issue_client_secret", "apps:remove_client_secret", "apps:update_sso"}
	if !slices.Equal(actions, want) {
		t.Errorf("actions = %v", actions)
	}
	issued := f.events.events[0]
	if issued.Details["client_secret_id"] != id || issued.Details["name"] != "本番" || issued.Details["expires_at"] != f.now.AddDate(0, 0, 365).Format(time.RFC3339) {
		t.Errorf("issued = %+v", issued.Details)
	}
	if removed := f.events.events[4].Details["removed_client_secrets"]; !slices.Equal(removed.([]string), []string{second.ClientSecret.ID().String()}) {
		t.Errorf("removed = %v", removed)
	}

	// A public app issues none.
	if _, err := f.issue(apiOwner, appID, domain.ClientSecretInput{Name: "x", ExpiresInDays: 1}); !errors.Is(err, domain.ErrPublicClientSecret) {
		t.Errorf("public: %v", err)
	}
}

func TestClientSecretRefusals(t *testing.T) {
	f := newSSO(t)
	appID := f.newApp(t, "注文")
	if _, err := f.create(apiOwner, appID, webSSO); err != nil {
		t.Fatal(err)
	}
	out, err := f.issue(apiOwner, appID, domain.ClientSecretInput{Name: "本番", ExpiresInDays: 365})
	if err != nil {
		t.Fatal(err)
	}
	id := out.ClientSecret.ID().String()
	noSSO := f.newApp(t, "在庫")
	f.events.events = nil

	var denial *audit.Denial
	if _, err := f.issue(apiNotOwner, appID, domain.ClientSecretInput{Name: "x", ExpiresInDays: 1}); !errors.Is(err, app.ErrNotAllowedChangeSSO) ||
		!errors.As(err, &denial) || denial.Action != "apps:issue_client_secret" {
		t.Errorf("issue, not an owner: %v", err)
	}
	if err := f.setActive(apiNotOwner, appID, id, false); !errors.As(err, &denial) || denial.Action != "apps:disable_client_secret" {
		t.Errorf("disable, not an owner: %v", err)
	}
	if err := f.setActive(apiNotOwner, appID, id, true); !errors.As(err, &denial) || denial.Action != "apps:enable_client_secret" {
		t.Errorf("enable, not an owner: %v", err)
	}
	if err := f.remove(apiNotOwner, appID, id); !errors.As(err, &denial) || denial.Action != "apps:remove_client_secret" {
		t.Errorf("remove, not an owner: %v", err)
	}
	var invalid *domain.ValidationError
	if _, err := f.issue(apiNotOwner, "app-unknown1", domain.ClientSecretInput{ExpiresInDays: 731}); !errors.As(err, &invalid) {
		t.Errorf("an input error comes before the rest: %v", err)
	}
	for _, unknown := range []string{"cs-unknown1", "", "app-x"} {
		if err := f.setActive(apiOwner, appID, unknown, false); !errors.Is(err, domain.ErrClientSecretNotFound) {
			t.Errorf("disable %q: %v", unknown, err)
		}
		if err := f.remove(apiOwner, appID, unknown); !errors.Is(err, domain.ErrClientSecretNotFound) {
			t.Errorf("remove %q: %v", unknown, err)
		}
	}
	if _, err := f.issue(apiOwner, noSSO, domain.ClientSecretInput{Name: "x", ExpiresInDays: 1}); !errors.Is(err, domain.ErrSSONotFound) {
		t.Errorf("no SSO settings: %v", err)
	}
	if len(f.events.events) != 0 {
		t.Errorf("refusals recorded %+v", f.events.events)
	}
}
