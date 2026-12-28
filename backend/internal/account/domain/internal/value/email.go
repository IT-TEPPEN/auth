package value

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// Email is trimmed and has a lower-cased domain part.
type Email struct{ value string }

// Special-use domains that cannot be used in an email address.
var specialUseDomains = []string{"arpa", "invalid", "local", "localhost", "onion", "test"}

// NewEmail accepts the same addresses as pydantic's EmailStr, as the API always has.
func NewEmail(s string) (Email, error) {
	invalid := &validation.Violation{Kind: validation.KindInvalidFormat}
	s = strings.TrimSpace(s)
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 || len(s) > 254 {
		return Email{}, invalid
	}
	local, domain := s[:at], strings.ToLower(s[at+1:])
	if utf8.RuneCountInString(local) > 64 {
		return Email{}, invalid
	}
	if _, err := mail.ParseAddress(local + "@example.com"); err != nil {
		return Email{}, invalid
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return Email{}, invalid
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || strings.HasPrefix(l, "-") || strings.HasSuffix(l, "-") {
			return Email{}, invalid
		}
		for _, r := range l {
			if !(r == '-' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127) {
				return Email{}, invalid
			}
		}
	}
	if strings.Trim(labels[len(labels)-1], "0123456789") == "" {
		return Email{}, invalid
	}
	for _, d := range specialUseDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			return Email{}, invalid
		}
	}
	return Email{value: local + "@" + domain}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreEmail(s string) Email { return Email{value: s} }

func (e Email) String() string { return e.value }
