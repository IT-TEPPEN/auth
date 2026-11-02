// Package model holds the refresh session entity and the token owner. It may import only value.
package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

var (
	ErrTokenMissing  = errors.New("トークンがありません")
	ErrTokenInvalid  = errors.New("トークンが正しくありません")
	ErrTokenExpired  = errors.New("トークンの期限が切れています")
	ErrTokenAudience = errors.New("トークンの宛先（aud）が違います")
)

var ErrInvalidRefreshSessionID = errors.New("リフレッシュセッションを特定する値が正しくありません")

// RefreshSessionID identifies a refresh session by account, key and audience.
type RefreshSessionID struct {
	account  value.AccountID
	key      value.SessionKey
	audience value.Audience
}

func NewRefreshSessionID(account value.AccountID, key value.SessionKey, audience value.Audience) (RefreshSessionID, error) {
	if account.IsZero() || key.IsZero() || audience.IsZero() {
		return RefreshSessionID{}, ErrInvalidRefreshSessionID
	}
	return RefreshSessionID{account: account, key: key, audience: audience}, nil
}

func (id RefreshSessionID) AccountID() value.AccountID { return id.account }

func (id RefreshSessionID) Key() value.SessionKey { return id.key }

func (id RefreshSessionID) Audience() value.Audience { return id.audience }

func (id RefreshSessionID) IsZero() bool { return id.account.IsZero() }

// RefreshSession is a valid refresh token. Signing out deletes it.
type RefreshSession struct {
	id        RefreshSessionID
	expiresAt time.Time
}

func NewRefreshSession(id RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	if id.IsZero() {
		return RefreshSession{}, ErrInvalidRefreshSessionID
	}
	return RefreshSession{id: id, expiresAt: expiresAt}, nil
}

func (s RefreshSession) ID() RefreshSessionID { return s.id }

func (s RefreshSession) ExpiresAt() time.Time { return s.expiresAt }

// Subject is the token owner, read from other contexts through a port.
type Subject struct {
	AccountID     value.AccountID
	Email         string
	EmailVerified bool
	IsAdmin       bool
	Profile       *SubjectProfile // nil until the profile is registered
	Organization  *Organization   // nil if the user belongs to no organization
}

type SubjectProfile struct {
	EmployeeNum string
	LastName    string
	FirstName   string
	PhsNumber   *string
}

type Organization struct {
	ID       int64
	Name     string
	FullName string // names from the root down to the organization, joined by spaces; empty if it is deleted
}
