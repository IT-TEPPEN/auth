package value

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrInvalidAppID = errors.New("アプリの ID が正しくありません")

// AppIDPrefix and AppIDRandomLength give IDs of "app-" and 8 letters or digits.
const (
	AppIDPrefix       = "app-"
	AppIDRandomLength = 8
	appIDMaxLength    = 64
)

// AppID is "app-" followed by letters or digits. IDs are issued by the repository.
type AppID struct{ value string }

func NewAppID(s string) (AppID, error) {
	rest, ok := strings.CutPrefix(s, AppIDPrefix)
	if !ok || rest == "" || len(s) > appIDMaxLength || !alphanumeric(rest) {
		return AppID{}, ErrInvalidAppID
	}
	return AppID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAppID(s string) AppID { return AppID{value: s} }

func (id AppID) String() string { return id.value }

func (id AppID) IsZero() bool { return id.value == "" }

const AppNameMaxLength = 64

// AppName is what people see, on the consent screen too (ADR-026 §5); it need not be unique.
type AppName struct{ value string }

func NewAppName(s string) (AppName, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return AppName{}, &Violation{Kind: KindTooShort, Min: 1}
	case n > AppNameMaxLength:
		return AppName{}, &Violation{Kind: KindTooLong, Max: AppNameMaxLength}
	}
	return AppName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAppName(s string) AppName { return AppName{value: s} }

func (n AppName) String() string { return n.value }

// AppValues are the checked values of an app as a person enters it.
type AppValues struct {
	Name        AppName
	Description Description
}

// AppChange are the checked values an owner changes in an app; nil fields stay as they are.
type AppChange struct {
	Name        *AppName
	Description *Description
}
