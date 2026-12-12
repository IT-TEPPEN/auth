package model

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func TestNewRefreshSession(t *testing.T) {
	id, _ := value.NewAccountID(7)
	key, _ := value.NewSessionKey("k")
	sid, _ := value.NewRefreshSessionID(id, key, value.DefaultAudience())

	s, err := NewRefreshSession(sid, time.Unix(100, 0))
	if err != nil || s.ID() != sid || !s.ExpiresAt().Equal(time.Unix(100, 0)) {
		t.Errorf("s = %+v, err = %v", s, err)
	}
	if _, err := NewRefreshSession(value.RefreshSessionID{}, time.Now()); !errors.Is(err, value.ErrInvalidRefreshSessionID) {
		t.Errorf("ゼロ値の組でセッションを作れました: %v", err)
	}
}

func TestHandoffSession(t *testing.T) {
	id, _ := value.NewAccountID(7)
	key, _ := value.NewSessionKey("k")
	now := time.Unix(1000, 0)
	app, _ := value.NewApplicationAudience("other_app")
	sid, _ := value.NewRefreshSessionID(id, key, app)

	s, err := NewHandoffSession(sid, now)
	if err != nil || !s.ExpiresAt().Equal(now.Add(5*time.Minute)) {
		t.Fatalf("s = %+v, %v", s, err)
	}
	if s.IsExpired(now.Add(4*time.Minute)) || !s.IsExpired(now.Add(5*time.Minute)) {
		t.Error("IsExpired")
	}
	own, _ := value.NewRefreshSessionID(id, key, value.DefaultAudience())
	if _, err := NewHandoffSession(own, now); !errors.Is(err, ErrHandoffForDefaultAudience) {
		t.Errorf("default audience: %v", err)
	}
}

func TestRefreshSessionExpiryIsInWholeSeconds(t *testing.T) {
	account, _ := value.NewAccountID(7)
	key, _ := value.NewSessionKey("k")
	id, _ := value.NewRefreshSessionID(account, key, value.DefaultAudience())
	s, err := NewRefreshSession(id, time.Date(2026, 1, 1, 0, 0, 5, 999_999_999, time.UTC))
	if err != nil || !s.ExpiresAt().Equal(time.Date(2026, 1, 1, 0, 0, 5, 0, time.UTC)) {
		t.Errorf("expires at %v, %v", s.ExpiresAt(), err)
	}
}

func TestDeletionsMakeEvents(t *testing.T) {
	account, _ := value.NewAccountID(7)
	key, _ := value.NewSessionKey("k")
	id, _ := value.NewRefreshSessionID(account, key, value.DefaultAudience())
	session, err := NewRefreshSession(id, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got := session.Events(); len(got) != 0 {
		t.Errorf("new session has events: %+v", got)
	}
	session.SignOut()
	session.Remove(account)
	want := []Event{SignedOut{Session: id}, RefreshSessionRemoved{By: account, Session: id}}
	if got := session.Events(); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v, want %+v", got, want)
	}
}
