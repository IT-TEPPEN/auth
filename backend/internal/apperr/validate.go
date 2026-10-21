package apperr

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

// Checker は、入力チェックのエラーを順に集める。
// メッセージと type は Python 版（pydantic と fastddd）と同じにする。
type Checker struct {
	errs []FieldError
}

// Err は、エラーがあれば 400 のエラーを返す。なければ nil。
func (c *Checker) Err() error {
	if len(c.errs) == 0 {
		return nil
	}
	return Validation(c.errs)
}

func (c *Checker) add(name, typ, msg string) {
	c.errs = append(c.errs, FieldError{Msg: msg, Name: name, Type: typ})
}

// String は必須の文字列の長さを確かめる。nil は「文字列ではない」エラーになる。
func (c *Checker) String(name string, v *string, min, max int) {
	if v == nil {
		c.add(name, "string_type", "文字列で入力してください。入力タイプ(<class 'NoneType'>)")
		return
	}
	c.length(name, *v, min, max)
}

// OptionalString は、nil を許す文字列の長さを確かめる。
func (c *Checker) OptionalString(name string, v *string, min, max int) {
	if v != nil {
		c.length(name, *v, min, max)
	}
}

func (c *Checker) length(name, v string, min, max int) {
	n := utf8.RuneCountInString(v)
	switch {
	case n < min:
		c.add(name, "string_too_short", fmt.Sprintf("%d文字以上で入力してください。", min))
	case n > max:
		c.add(name, "string_too_long", fmt.Sprintf("%d文字以内で入力してください。", max))
	}
}

// Email はメールアドレスを確かめ、正規化したもの（前後の空白を除き、ドメインを小文字にしたもの）を返す。
func (c *Checker) Email(name string, v *string) string {
	if v == nil {
		c.add(name, "string_type", "文字列で入力してください。入力タイプ(<class 'NoneType'>)")
		return ""
	}
	normalized, ok := NormalizeEmail(*v)
	if !ok {
		c.add(name, "value_error", "正しいメールアドレスを入力してください。")
	}
	return normalized
}

// 予約されていて、メールアドレスに使えないドメイン（email-validator と同じ）
var specialUseDomains = []string{"arpa", "invalid", "local", "localhost", "onion", "test"}

// NormalizeEmail は、Python 版（pydantic の EmailStr）と同じ範囲でメールアドレスを確かめ、正規化する。
func NormalizeEmail(s string) (string, bool) {
	s = strings.TrimSpace(s)
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 || len(s) > 254 {
		return "", false
	}
	local, domain := s[:at], strings.ToLower(s[at+1:])
	if utf8.RuneCountInString(local) > 64 {
		return "", false
	}
	if _, err := mail.ParseAddress(local + "@example.com"); err != nil {
		return "", false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return "", false
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || strings.HasPrefix(l, "-") || strings.HasSuffix(l, "-") {
			return "", false
		}
		for _, r := range l {
			if !(r == '-' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127) {
				return "", false
			}
		}
	}
	tld := labels[len(labels)-1]
	if strings.Trim(tld, "0123456789") == "" {
		return "", false
	}
	for _, d := range specialUseDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			return "", false
		}
	}
	return local + "@" + domain, true
}
