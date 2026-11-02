// Package model holds the session entities. It may import only value.
package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// RefreshSession is a valid refresh token. Signing out deletes it.
type RefreshSession struct {
	id        value.RefreshSessionID
	expiresAt time.Time
}

func NewRefreshSession(id value.RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	if id.IsZero() {
		return RefreshSession{}, value.ErrInvalidRefreshSessionID
	}
	return RefreshSession{id: id, expiresAt: expiresAt}, nil
}

func (s RefreshSession) ID() value.RefreshSessionID { return s.id }

func (s RefreshSession) ExpiresAt() time.Time { return s.expiresAt }
