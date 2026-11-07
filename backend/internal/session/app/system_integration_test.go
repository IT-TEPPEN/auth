//go:build integration

package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// fakeSystemUsers stands in for the systemuser context. Keys map access keys to system user IDs.
type fakeSystemUsers struct {
	users map[string]domain.SystemSubject
	keys  map[string]string
}

func (f fakeSystemUsers) ByAccessKey(_ context.Context, key string) (*domain.SystemSubject, error) {
	id, ok := f.keys[key]
	if !ok {
		return nil, app.ErrInvalidAccessKey
	}
	s := f.users[id]
	return &s, nil
}

func (f fakeSystemUsers) ByID(_ context.Context, id domain.SystemUserID) (*domain.SystemSubject, error) {
	s, ok := f.users[id.String()]
	if !ok {
		return nil, nil
	}
	return &s, nil
}

func sysID(s string) domain.SystemUserID {
	id, _ := domain.NewSystemUserID(s)
	return id
}

var systemUsers = fakeSystemUsers{
	users: map[string]domain.SystemSubject{
		"sysuser-abcd1234": {ID: sysID("sysuser-abcd1234"), Name: "batch", OwnerID: 7, Active: true, ApplicationURLs: []string{"https://a", "https://b"}},
		"sysuser-noapp000": {ID: sysID("sysuser-noapp000"), Name: "noapp", OwnerID: 7, Active: true},
		"sysuser-deleted0": {ID: sysID("sysuser-deleted0"), Name: "gone", OwnerID: 7, Deleted: true, ApplicationURLs: []string{"https://a"}},
	},
	keys: map[string]string{"key": "sysuser-abcd1234", "noapp": "sysuser-noapp000"},
}

func TestSystemUserTokens(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)

	tokens, err := svc.IssueForSystemUser(ctx, "key")
	if err != nil {
		t.Fatal(err)
	}
	// The access token is for each application URL.
	for _, aud := range []string{"https://a", "https://b"} {
		p, err := svc.Authenticate(ctx, tokens.AccessToken, aud)
		if err != nil || p.Claims["sub"] != "sysuser-abcd1234" || p.Claims["user_type"] != "system_user" {
			t.Errorf("aud %s: %+v, %v", aud, p, err)
		}
	}
	if _, err := svc.Authenticate(ctx, tokens.AccessToken, ""); !errors.Is(err, app.ErrInvalidAccessToken) {
		t.Errorf("this application must not accept it: %v", err)
	}

	refreshed, err := svc.RefreshForSystemUser(ctx, tokens.RefreshToken)
	if err != nil || refreshed.AccessToken == "" {
		t.Fatalf("refresh: %v", err)
	}
	if _, err := svc.RefreshForSystemUser(ctx, tokens.AccessToken); !errors.Is(err, app.ErrInvalidSystemRefreshToken) {
		t.Errorf("an access token as the refresh token: %v", err)
	}
	user, err := svc.Issue(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RefreshForSystemUser(ctx, user.RefreshToken); !errors.Is(err, app.ErrInvalidSystemRefreshToken) {
		t.Errorf("a user's refresh token: %v", err)
	}
}

func TestSystemUserTokenErrors(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	if _, err := svc.IssueForSystemUser(ctx, "unknown"); !errors.Is(err, app.ErrInvalidAccessKey) {
		t.Errorf("unknown key: %v", err)
	}
	if _, err := svc.IssueForSystemUser(ctx, "noapp"); !errors.Is(err, domain.ErrNoApplication) {
		t.Errorf("no application: %v", err)
	}
	if _, err := svc.IssueTemporaryToken(ctx, "unknown"); !errors.Is(err, app.ErrInvalidAccessKey) {
		t.Errorf("temporary token with an unknown key: %v", err)
	}
}

func TestTemporaryToken(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	tok, err := svc.IssueTemporaryToken(ctx, "key")
	if err != nil {
		t.Fatal(err)
	}
	if len(tok.Token) != 256 || time.Until(tok.ExpiresAt) > domain.TemporaryTokenLifetime {
		t.Errorf("token %+v", tok)
	}
}
