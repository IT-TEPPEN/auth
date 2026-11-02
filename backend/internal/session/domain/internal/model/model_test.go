package model

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func TestNewRefreshSessionID(t *testing.T) {
	id, _ := value.NewAccountID(7)
	key, _ := value.NewSessionKey("k")
	aud := value.DefaultAudience()

	cases := []struct {
		name string
		id   value.AccountID
		key  value.SessionKey
		aud  value.Audience
	}{
		{"ID がゼロ値", value.AccountID{}, key, aud},
		{"key がゼロ値", id, value.SessionKey{}, aud},
		{"宛先がゼロ値", id, key, value.Audience{}},
	}
	for _, c := range cases {
		if _, err := NewRefreshSessionID(c.id, c.key, c.aud); !errors.Is(err, ErrInvalidRefreshSessionID) {
			t.Errorf("%s: err = %v", c.name, err)
		}
	}

	sid, err := NewRefreshSessionID(id, key, aud)
	if err != nil || sid.AccountID() != id || sid.Key() != key || sid.Audience() != aud {
		t.Fatalf("sid = %+v, err = %v", sid, err)
	}
	s, err := NewRefreshSession(sid, time.Unix(100, 0))
	if err != nil || s.ID() != sid || !s.ExpiresAt().Equal(time.Unix(100, 0)) {
		t.Errorf("s = %+v, err = %v", s, err)
	}
	if _, err := NewRefreshSession(RefreshSessionID{}, time.Now()); !errors.Is(err, ErrInvalidRefreshSessionID) {
		t.Errorf("ゼロ値の組でセッションを作れました: %v", err)
	}
}
