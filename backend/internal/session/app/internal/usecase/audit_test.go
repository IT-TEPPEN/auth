package usecase

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

func TestEveryEventHasAnAuditEvent(t *testing.T) {
	by, _ := domain.NewAccountID(9)
	key, _ := domain.NewSessionKey("k")
	session, _ := domain.NewRefreshSessionID(by, key, domain.DefaultAudience())
	for _, c := range []struct {
		event  domain.Event
		action string
	}{
		{domain.SignedOut{Session: session}, actionSignOut},
		{domain.RefreshSessionRemoved{By: by, Session: session}, actionDeleteSession},
	} {
		got, err := AuditEventOf(c.event)
		if err != nil || got.Action != c.action || got.Actor.ID != "9" || got.Target.ID != "k" {
			t.Errorf("%T: %+v, %v", c.event, got, err)
		}
	}
}

func TestSigningKeyCreatedIsRecordedAsTheSystem(t *testing.T) {
	got, err := AuditEventOf(domain.SigningKeyCreated{})
	if err != nil || got.Action != actionCreateSigningKey || got.Actor.Type != "system" {
		t.Errorf("%+v, %v", got, err)
	}
}
