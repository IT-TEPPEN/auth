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

// AppInput is an app as a person enters it.
type AppInput struct {
	Name        string
	Description string
}

// AppValues are the checked values of an AppInput.
type AppValues struct {
	Name        AppName
	Description Description
}

// ValidateApp checks every field and returns all violations at once, named after the request's fields.
func ValidateApp(in AppInput) (AppValues, error) {
	var v Violations
	var out AppValues
	var err error
	out.Name, err = NewAppName(in.Name)
	v.Add("name", err)
	out.Description, err = NewDescription(in.Description)
	v.Add("description", err)
	if err := v.Err(); err != nil {
		return AppValues{}, err
	}
	return out, nil
}

// AppChangeInput is what an owner changes in an app; nil fields stay as they are.
type AppChangeInput struct {
	Name        *string
	Description *string
}

// AppChange are the checked values of an AppChangeInput; nil fields stay as they are.
type AppChange struct {
	Name        *AppName
	Description *Description
}

// ValidateAppChange checks the fields that are there, as ValidateApp does.
func ValidateAppChange(in AppChangeInput) (AppChange, error) {
	var v Violations
	var out AppChange
	if in.Name != nil {
		name, err := NewAppName(*in.Name)
		v.Add("name", err)
		out.Name = &name
	}
	if in.Description != nil {
		description, err := NewDescription(*in.Description)
		v.Add("description", err)
		out.Description = &description
	}
	if err := v.Err(); err != nil {
		return AppChange{}, err
	}
	return out, nil
}
