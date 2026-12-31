// Package value holds the grant context's value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import "errors"

var (
	ErrInvalidTokenGrantID  = errors.New("一時トークンの許可の ID が正しくありません")
	ErrInvalidAppID         = errors.New("アプリの ID が正しくありません")
	ErrInvalidSystemUserID  = errors.New("システムユーザーの ID が正しくありません")
	ErrInvalidAPIIdentifier = errors.New("API の識別子が正しくありません")
)

// TokenGrantID is the jti of the token that stands for the grant.
type TokenGrantID struct{ value string }

func NewTokenGrantID(s string) (TokenGrantID, error) {
	if s == "" {
		return TokenGrantID{}, ErrInvalidTokenGrantID
	}
	return TokenGrantID{value: s}, nil
}

func (id TokenGrantID) String() string { return id.value }

func (id TokenGrantID) IsZero() bool { return id.value == "" }

// AppID, SystemUserID and APIIdentifier refer to what the client and systemuser contexts keep. The
// grant context does not know their formats.
type AppID struct{ value string }

func NewAppID(s string) (AppID, error) {
	if s == "" {
		return AppID{}, ErrInvalidAppID
	}
	return AppID{value: s}, nil
}

func (id AppID) String() string { return id.value }

func (id AppID) IsZero() bool { return id.value == "" }

type SystemUserID struct{ value string }

func NewSystemUserID(s string) (SystemUserID, error) {
	if s == "" {
		return SystemUserID{}, ErrInvalidSystemUserID
	}
	return SystemUserID{value: s}, nil
}

func (id SystemUserID) String() string { return id.value }

func (id SystemUserID) IsZero() bool { return id.value == "" }

// APIIdentifier is the aud of the tokens for the API.
type APIIdentifier struct{ value string }

func NewAPIIdentifier(s string) (APIIdentifier, error) {
	if s == "" {
		return APIIdentifier{}, ErrInvalidAPIIdentifier
	}
	return APIIdentifier{value: s}, nil
}

func (i APIIdentifier) String() string { return i.value }

func (i APIIdentifier) IsZero() bool { return i.value == "" }
