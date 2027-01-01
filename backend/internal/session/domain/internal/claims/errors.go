package claims

import (
	"errors"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// Token verification errors, returned by the TokenCodec port.
var (
	ErrTokenMissing  = errors.New("トークンがありません")
	ErrTokenInvalid  = errors.New("トークンが正しくありません")
	ErrTokenExpired  = errors.New("トークンの期限が切れています")
	ErrTokenAudience = errors.New("トークンの宛先（aud）が違います")
	// ErrNotStandardToken is an ErrTokenInvalid for what does not even claim to be a standard-format
	// access token.
	ErrNotStandardToken = fmt.Errorf("%w: 標準形式ではありません", ErrTokenInvalid)
)

// WrongAudienceError is an ErrTokenAudience that tells which token it was: one this server issued, not
// yet ended, for another audience.
type WrongAudienceError struct{ Token value.StandardAccessToken }

func (e *WrongAudienceError) Error() string { return ErrTokenAudience.Error() }

func (e *WrongAudienceError) Unwrap() error { return ErrTokenAudience }
