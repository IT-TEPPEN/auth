package usecase

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

func TestEveryEventHasAnAuditEvent(t *testing.T) {
	by, _ := domain.NewAccountID(9)
	for _, c := range []struct {
		event  domain.Event
		action string
	}{
		{domain.SystemUserCreated{By: by}, actionCreate},
		{domain.SystemUserRenamed{By: by}, actionUpdate},
		{domain.ApplicationURLsChanged{By: by}, actionUpdate},
		{domain.SystemUserActiveChanged{By: by, Active: true}, actionReactivate},
		{domain.SystemUserActiveChanged{By: by}, actionDeactivate},
		{domain.SystemUserDeleted{By: by}, actionDelete},
		{domain.SystemUserDeletedWithAccessKeys{By: by}, actionDelete},
		{domain.ManagerAdded{By: by}, actionAddManager},
		{domain.ManagerRemoved{By: by}, actionRemoveManager},
		{domain.AccessKeyIssued{By: by}, actionCreateKey},
		{domain.AccessKeyActiveChanged{By: by}, actionUpdateKey},
		{domain.AccessKeyRemoved{By: by}, actionDeleteKey},
	} {
		got, err := AuditEventOf(c.event)
		if err != nil || got.Action != c.action || got.Actor.ID != "9" {
			t.Errorf("%T: %+v, %v", c.event, got, err)
		}
	}
}
