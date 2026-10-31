package value

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

// Email はメールアドレス。前後の空白を除き、ドメインを小文字にして持つ。
type Email struct{ value string }

// 予約されていて、メールアドレスに使えないドメイン
var specialUseDomains = []string{"arpa", "invalid", "local", "localhost", "onion", "test"}

// NewEmail は、メールアドレスを確かめて正規化する（Python 版の pydantic の EmailStr と同じ範囲）。
func NewEmail(s string) (Email, error) {
	invalid := &Violation{Kind: KindInvalid}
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

// RestoreEmail は、保存済みの値から Email を作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestoreEmail(s string) Email { return Email{value: s} }

func (e Email) String() string { return e.value }
