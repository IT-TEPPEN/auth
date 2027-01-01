package model

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func TestTemporaryTokensAreForOneAPIWithoutScopes(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	id, _ := value.NewTokenID("token-1")
	app, _ := value.NewClientID("app-1")
	orchestrator, _ := value.SystemUserSubject("sysuser-1")
	wiki, _ := value.NewResourceAudience("https://auth.example/apis/api-wiki")
	lifetime, _ := value.NewAccessTokenLifetime(10 * time.Minute)
	details, err := value.ParseAuthorizationDetails(wiki, `[{"version":1,"type":"https://auth.example/apis/api-wiki","actions":["read"],"targets":{},"conditions":{"source_networks":["10.20.0.0/16"]}}]`)
	if err != nil {
		t.Fatal(err)
	}

	token, err := NewTemporaryToken(id, app, orchestrator, details, lifetime, now)
	if err != nil {
		t.Fatal(err)
	}
	if got := token.AccessToken(); got.Audience() != wiki || !got.Scopes().IsEmpty() || got.Subject() != orchestrator || got.Client() != app ||
		got.JWTID() != id || token.ID() != id || !got.ExpiresAt().Equal(now.Add(10*time.Minute)) {
		t.Errorf("token = %+v", got)
	}

	account, _ := value.NewAccountID(1)
	person, _ := value.UserSubject(account)
	if _, err := NewTemporaryToken(id, app, person, details, lifetime, now); !errors.Is(err, value.ErrInvalidTokenSubject) {
		t.Errorf("of a person: %v", err)
	}
	if _, err := NewTemporaryToken(id, app, orchestrator, value.AuthorizationDetails{}, lifetime, now); !errors.Is(err, value.ErrInvalidAuthorizationDetails) {
		t.Errorf("allowing nothing said: %v", err)
	}
}
