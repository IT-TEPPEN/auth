package value

import (
	"strings"
	"testing"
	"time"
)

func TestValidateClientSecret(t *testing.T) {
	name, lifetime, err := ValidateClientSecret("本番サーバー", 365)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if name.String() != "本番サーバー" || !lifetime.ExpiresAt(t0).Equal(t0.AddDate(0, 0, 365)) {
		t.Errorf("name %q, expires %v", name, lifetime.ExpiresAt(t0))
	}
	if _, _, err := ValidateClientSecret("a", MaxClientSecretLifetimeDays); err != nil {
		t.Errorf("two years: %v", err)
	}
	for name, tc := range map[string]struct {
		name string
		days int64
		want string
	}{
		"nothing":       {"", 0, "name=too_short/1/0 expires_in_days=too_short/1/0"},
		"too long":      {strings.Repeat("a", 65), 731, "name=too_long/0/64 expires_in_days=too_long/0/730"},
		"negative days": {"a", -1, "expires_in_days=too_short/1/0"},
	} {
		if _, _, err := ValidateClientSecret(tc.name, tc.days); violations(err) != tc.want {
			t.Errorf("%s: %s", name, violations(err))
		}
	}
}

func TestClientSecretIDAndHash(t *testing.T) {
	if _, err := NewClientSecretID("cs-abc123XY"); err != nil {
		t.Error(err)
	}
	for _, s := range []string{"", "cs-", "abc123", "cs-a_b", "api-abc"} {
		if _, err := NewClientSecretID(s); err == nil {
			t.Errorf("NewClientSecretID(%q) passed", s)
		}
	}
	if _, err := NewClientSecretHash(strings.Repeat("0a", 32)); err != nil {
		t.Error(err)
	}
	for _, s := range []string{"", strings.Repeat("0A", 32), strings.Repeat("0a", 31), strings.Repeat("zz", 32)} {
		if _, err := NewClientSecretHash(s); err == nil {
			t.Errorf("NewClientSecretHash(%q) passed", s)
		}
	}
}
