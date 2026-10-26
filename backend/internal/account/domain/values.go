package domain

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

// ID はアカウントの ID。
type ID int64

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
// 呼んでよいのは、このコンテキストの infra だけ（archtest で確かめる）。
func RestoreEmail(s string) Email { return Email{value: s} }

func (e Email) String() string { return e.value }

// パスワードの文字数
const (
	PasswordMinLength = 8
	PasswordMaxLength = 50
)

// Password は、文字数の決まりを満たした、平文のパスワード。保存はしない。
type Password struct{ value string }

// NewPassword は、パスワードの文字数を確かめる。
func NewPassword(s string) (Password, error) {
	if err := checkLength(s, PasswordMinLength, PasswordMaxLength); err != nil {
		return Password{}, err
	}
	return Password{value: s}, nil
}

// Plain は平文を返す（ハッシュを作るときだけ使う）。
func (p Password) Plain() string { return p.value }

// PasswordHash は、保存するパスワードのハッシュ。方式を含む文字列。
type PasswordHash string

// EmployeeNum は社員番号（1〜11 文字）。
type EmployeeNum struct{ value string }

// NewEmployeeNum は社員番号を確かめる。
func NewEmployeeNum(s string) (EmployeeNum, error) {
	if err := checkLength(s, 1, 11); err != nil {
		return EmployeeNum{}, err
	}
	return EmployeeNum{value: s}, nil
}

func (e EmployeeNum) String() string { return e.value }

// PersonName は姓または名（1〜50 文字）。
type PersonName struct{ value string }

// NewPersonName は姓・名を確かめる。
func NewPersonName(s string) (PersonName, error) {
	if err := checkLength(s, 1, 50); err != nil {
		return PersonName{}, err
	}
	return PersonName{value: s}, nil
}

func (n PersonName) String() string { return n.value }

// PhsNumber は PHS の番号（4 文字）。
type PhsNumber struct{ value string }

// NewPhsNumber は PHS の番号を確かめる。
func NewPhsNumber(s string) (PhsNumber, error) {
	if err := checkLength(s, 4, 4); err != nil {
		return PhsNumber{}, err
	}
	return PhsNumber{value: s}, nil
}

func (p PhsNumber) String() string { return p.value }

func checkLength(s string, min, max int) error {
	n := utf8.RuneCountInString(s)
	switch {
	case n < min:
		return &Violation{Kind: KindTooShort, Min: min}
	case n > max:
		return &Violation{Kind: KindTooLong, Max: max}
	}
	return nil
}
