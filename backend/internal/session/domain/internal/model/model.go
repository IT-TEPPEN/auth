// Package model holds the session entities. It may import only value.
package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

var ErrRefreshSessionNotFound = errors.New("有効なリフレッシュセッションがありません")

// RefreshSession is a valid refresh token. Signing out deletes it.
type RefreshSession struct {
	id        value.RefreshSessionID
	expiresAt time.Time
	events    []Event
}

// NewRefreshSession keeps the expiry in whole seconds, like a token's exp.
func NewRefreshSession(id value.RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	if id.IsZero() {
		return RefreshSession{}, value.ErrInvalidRefreshSessionID
	}
	return RefreshSession{id: id, expiresAt: expiresAt.Truncate(time.Second)}, nil
}

// HandoffLifetime is how long the first refresh session for another application lives: the
// application receives it from the browser and is expected to refresh it right away.
const HandoffLifetime = 5 * time.Minute

var ErrHandoffForDefaultAudience = errors.New("このアプリ自身のセッションは受け渡しに使えません")

// NewHandoffSession is the first refresh session issued for another application.
func NewHandoffSession(id value.RefreshSessionID, now time.Time) (RefreshSession, error) {
	if id.Audience().IsDefault() {
		return RefreshSession{}, ErrHandoffForDefaultAudience
	}
	return NewRefreshSession(id, now.Add(HandoffLifetime))
}

func (s RefreshSession) ID() value.RefreshSessionID { return s.id }

// IsExpired: an expired session cannot be refreshed, even if its token has not expired yet.
func (s RefreshSession) IsExpired(now time.Time) bool { return !now.Before(s.expiresAt) }

func (s RefreshSession) ExpiresAt() time.Time { return s.expiresAt }

// Events are the changes made since the session was created or restored.
func (s *RefreshSession) Events() []Event { return slices.Clone(s.events) }

func (s *RefreshSession) SignOut() { s.events = append(s.events, SignedOut{Session: s.id}) }

func (s *RefreshSession) Remove(by value.AccountID) {
	s.events = append(s.events, RefreshSessionRemoved{By: by, Session: s.id})
}
