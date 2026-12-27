package claims

import (
	"errors"
	"fmt"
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
