package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

// Stop is an administrator's stop of the app: every token of it is refused until it is resumed
// (ADR-026 §4). What it was approved for and allowed stays as it is.
type Stop struct {
	By value.AccountID
	At time.Time
}

// Stop does nothing to an app already stopped.
func (a *App) Stop(by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.stop != nil:
		return nil
	}
	a.stop = &Stop{By: by, At: now}
	a.updatedAt = now
	a.events = append(a.events, AppStopped{By: by, App: a.id})
	return nil
}

// Resume does nothing to an app not stopped.
func (a *App) Resume(by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.stop == nil:
		return nil
	}
	a.stop = nil
	a.updatedAt = now
	a.events = append(a.events, AppResumed{By: by, App: a.id})
	return nil
}

func (a *App) IsStopped() bool { return a.stop != nil }

// Stopped is nil unless the app is stopped.
func (a *App) Stopped() *Stop {
	if a.stop == nil {
		return nil
	}
	stop := *a.stop
	return &stop
}
