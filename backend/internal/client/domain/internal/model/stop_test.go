package model

import (
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

func TestAStoppedAppSignsNobodyIn(t *testing.T) {
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	admin := mustAccount(t, 1)
	a := RestoreApp(AppSnapshot{ID: value.RestoreAppID("app_1"), Owners: []value.AccountID{mustAccount(t, 7)}, Approval: &Approval{ApprovedBy: admin}})
	id, err := value.NewConsentID(a.ID(), mustAccount(t, 7))
	if err != nil {
		t.Fatal(err)
	}
	openid := scopeNames(t, "openid")
	consent := NoConsent(id)
	consent.Give(openid, now)
	if !a.MaySignIn(consent, openid, now) {
		t.Fatal("before stopping")
	}
	for range 2 {
		if err := a.Stop(admin, now); err != nil {
			t.Fatal(err)
		}
	}
	if stop := a.Stopped(); a.MaySignIn(consent, openid, now) || !a.IsStopped() || stop.By != admin || !stop.At.Equal(now) {
		t.Errorf("stopped = %+v", stop)
	}
	if a.Approval() == nil {
		t.Error("the approval went with the stop")
	}
	for range 2 {
		if err := a.Resume(admin, now); err != nil {
			t.Fatal(err)
		}
	}
	if !a.MaySignIn(consent, openid, now) || a.Stopped() != nil {
		t.Error("after resuming")
	}
	if events := a.Events(); len(events) != 2 || events[0] != (AppStopped{By: admin, App: a.ID()}) || events[1] != (AppResumed{By: admin, App: a.ID()}) {
		t.Errorf("events = %+v", events)
	}
}
