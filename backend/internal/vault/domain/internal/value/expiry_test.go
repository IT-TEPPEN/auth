package value

import (
	"testing"
	"time"
)

func TestExpiryNoticeTellsTheState(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { t := now.Add(d); return &t }
	day := 24 * time.Hour
	for _, c := range []struct {
		expiresAt *time.Time
		want      ExpiryState
	}{
		{nil, ExpiryNone},
		{at(-time.Second), ExpiryExpired},
		{at(0), ExpiryExpired},
		{at(time.Second), ExpiryExpiring},
		{at(30*day - time.Second), ExpiryExpiring},
		{at(30 * day), ExpiryValid},
	} {
		if got := DefaultExpiryNotice.StateOf(c.expiresAt, now); got != c.want {
			t.Errorf("StateOf(%v) = %s, want %s", c.expiresAt, got, c.want)
		}
	}
	week, err := NewExpiryNotice(7)
	if err != nil || week.StateOf(at(8*day), now) != ExpiryValid || week.StateOf(at(6*day), now) != ExpiryExpiring {
		t.Errorf("a 7-day notice: %v", err)
	}
	if _, err := NewExpiryNotice(0); err != ErrInvalidExpiryNotice {
		t.Errorf("0 days: %v", err)
	}
}
