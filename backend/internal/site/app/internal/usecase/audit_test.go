package usecase

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

func TestEveryEventHasAnAuditEvent(t *testing.T) {
	by, _ := domain.NewAccountID(9)
	for _, c := range []struct {
		event  domain.Event
		action string
	}{
		{domain.SiteCreated{By: by}, actionCreate},
		{domain.SiteDeleted{By: by}, actionDelete},
	} {
		got, err := AuditEventOf(c.event)
		if err != nil || got.Action != c.action || got.Actor.ID != "9" {
			t.Errorf("%T: %+v, %v", c.event, got, err)
		}
	}
}
