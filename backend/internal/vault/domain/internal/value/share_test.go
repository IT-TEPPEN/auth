package value

import (
	"errors"
	"testing"
	"time"
)

func TestNewShareRefusesAnExpiredOne(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	group, _ := NewGroupID("group-b")
	if _, err := NewShare(group, &now, now); !errors.Is(err, ErrShareAlreadyExpired) {
		t.Errorf("expired: %v", err)
	}
	until := now.Add(time.Hour)
	share, err := NewShare(group, &until, now)
	if err != nil || share.Group() != group || !share.ExpiresAt().Equal(until) || !share.CreatedAt().Equal(now) {
		t.Fatalf("share = %+v, %v", share, err)
	}

	later := now.Add(time.Minute)
	renewed, err := share.WithExpiresAt(nil, later)
	if err != nil || renewed.ExpiresAt() != nil || !renewed.CreatedAt().Equal(now) || renewed.Equal(share) {
		t.Errorf("renewed = %+v, %v", renewed, err)
	}
	if _, err := share.WithExpiresAt(&now, later); !errors.Is(err, ErrShareAlreadyExpired) {
		t.Errorf("renewed expired: %v", err)
	}
	if same, _ := share.WithExpiresAt(&until, later); !same.Equal(share) {
		t.Errorf("the same expiry is another share: %+v", same)
	}
}
