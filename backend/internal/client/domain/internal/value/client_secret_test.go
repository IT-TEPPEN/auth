package value

import (
	"strings"
	"testing"
	"time"
)

func TestValidateClientSecret(t *testing.T) {
	values, err := ValidateClientSecret(ClientSecretInput{Name: "本番サーバー", ExpiresInDays: 365})
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if values.Name.String() != "本番サーバー" || !values.Lifetime.ExpiresAt(t0).Equal(t0.AddDate(0, 0, 365)) {
		t.Errorf("values = %+v", values)
	}
	if _, err := ValidateClientSecret(ClientSecretInput{Name: "a", ExpiresInDays: MaxClientSecretLifetimeDays}); err != nil {
		t.Errorf("two years: %v", err)
	}
	for name, tc := range map[string]struct {
		in   ClientSecretInput
		want string
	}{
		"nothing":       {ClientSecretInput{}, "name=too_short/1/0 expires_in_days=too_short/1/0"},
		"too long":      {ClientSecretInput{Name: strings.Repeat("a", 65), ExpiresInDays: 731}, "name=too_long/0/64 expires_in_days=too_long/0/730"},
		"negative days": {ClientSecretInput{Name: "a", ExpiresInDays: -1}, "expires_in_days=too_short/1/0"},
	} {
		if _, err := ValidateClientSecret(tc.in); violations(err) != tc.want {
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
