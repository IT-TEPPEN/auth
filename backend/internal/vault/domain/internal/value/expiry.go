package value

import (
	"errors"
	"time"
)

var ErrInvalidExpiryNotice = errors.New("期限を知らせ始める日数は 1 日以上にしてください")

// ExpiryNotice decides how long before its secret expires an item is told to be expiring
// (ADR-016 §9). It is a value, not a constant, so that what decides it (now a fixed number of days)
// can become a setting of administrators.
type ExpiryNotice struct{ days int }

// DefaultExpiryNotice leaves a month to make a new secret.
var DefaultExpiryNotice = ExpiryNotice{days: 30}

func NewExpiryNotice(days int) (ExpiryNotice, error) {
	if days < 1 {
		return ExpiryNotice{}, ErrInvalidExpiryNotice
	}
	return ExpiryNotice{days: days}, nil
}

func (n ExpiryNotice) Days() int { return n.days }

// StateOf tells the state of a secret that expires at expiresAt (nil if it does not).
func (n ExpiryNotice) StateOf(expiresAt *time.Time, now time.Time) ExpiryState {
	switch {
	case expiresAt == nil:
		return ExpiryNone
	case !expiresAt.After(now):
		return ExpiryExpired
	case expiresAt.Before(now.AddDate(0, 0, n.days)):
		return ExpiryExpiring
	default:
		return ExpiryValid
	}
}

// ExpiryState is where a secret is in its life, as an ExpiryNotice tells it.
type ExpiryState struct{ value string }

var (
	// ExpiryNone: the secret does not expire.
	ExpiryNone = ExpiryState{value: "none"}
	// ExpiryValid: it expires, but not yet within the notice.
	ExpiryValid    = ExpiryState{value: "valid"}
	ExpiryExpiring = ExpiryState{value: "expiring"}
	ExpiryExpired  = ExpiryState{value: "expired"}
)

func (s ExpiryState) String() string { return s.value }
