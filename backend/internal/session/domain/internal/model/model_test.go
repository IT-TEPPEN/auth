package model

import (
	"errors"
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
