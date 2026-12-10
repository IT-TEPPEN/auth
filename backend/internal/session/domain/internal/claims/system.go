package claims

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

var (
	// ErrSystemUserUnavailable: an inactive or deleted system user gets no tokens.
	ErrSystemUserUnavailable = errors.New("トークンを発行できないシステムユーザーです")
	// ErrNoApplication: a system user's access token is only for its applications (the aud),
	// so a system user without any gets no tokens.
	ErrNoApplication = errors.New("システムユーザーが利用するアプリケーションがありません")
)

const systemUserType = "system_user"

// SystemAccessClaims has the same claims as the Python version: aud lists the application URLs.
// iat, exp, jti, iss and token_type are added when signing.
func SystemAccessClaims(s value.SystemSubject) (map[string]any, error) {
	if err := issuable(s); err != nil {
		return nil, err
	}
	aud := make([]string, len(s.ApplicationURLs))
	copy(aud, s.ApplicationURLs)
	return map[string]any{
		"sub": s.ID.String(), "user_type": systemUserType, "name": s.Name, "owner_id": s.OwnerID, "aud": aud,
	}, nil
}

// SystemRefreshClaims has no aud, like the users' refresh tokens. System users have no refresh sessions:
// a refresh token stays valid until it expires (as in the Python version).
func SystemRefreshClaims(s value.SystemSubject) (map[string]any, error) {
	if err := issuable(s); err != nil {
		return nil, err
	}
	return map[string]any{"sub": s.ID.String(), "user_type": systemUserType}, nil
}

// ParseSystemRefreshClaims rejects refresh tokens of users (they have no user_type).
func ParseSystemRefreshClaims(c map[string]any) (value.SystemUserID, bool) {
	if t, _ := c["user_type"].(string); t != systemUserType {
		return value.SystemUserID{}, false
	}
	sub, _ := c["sub"].(string)
	id, err := value.NewSystemUserID(sub)
	return id, err == nil
}

// SystemUserAvailable says whether the system user may get any token, a temporary token included:
// a stopped or deleted one gets none (ADR-013).
func SystemUserAvailable(s value.SystemSubject) error {
	if !s.Active || s.Deleted {
		return ErrSystemUserUnavailable
	}
	return nil
}

func issuable(s value.SystemSubject) error {
	if err := SystemUserAvailable(s); err != nil {
		return err
	}
	if len(s.ApplicationURLs) == 0 {
		return ErrNoApplication
	}
	return nil
}
