package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

var (
	// ErrInvalidAccessKey is returned by the SystemUserDirectory port.
	ErrInvalidAccessKey          = errors.New("アクセスキーが無効です")
	ErrSystemUserNotFound        = errors.New("システムユーザーが見つかりません")
	ErrInvalidSystemRefreshToken = errors.New("システムユーザーのリフレッシュトークンが正しくありません")
	ErrSystemRefreshTokenExpired = errors.New("システムユーザーのリフレッシュトークンの期限が切れています")
)

type SystemTokens struct {
	AccessToken  string
	RefreshToken string
}

// IssueForSystemUser issues tokens for the system user of an access key.
func (s *Service) IssueForSystemUser(ctx context.Context, accessKey string) (_ *SystemTokens, err error) {
	defer derrors.Wrap(&err, "session.Service.IssueForSystemUser")
	subject, err := s.d.SystemUsers.ByAccessKey(ctx, accessKey)
	if err != nil {
		return nil, err
	}
	return s.systemTokens(ctx, *subject)
}

// RefreshForSystemUser issues new tokens for the system user of a refresh token.
// The refresh token stays valid (system users have no refresh sessions, as in the Python version).
func (s *Service) RefreshForSystemUser(ctx context.Context, refreshToken string) (_ *SystemTokens, err error) {
	defer derrors.Wrap(&err, "session.Service.RefreshForSystemUser")
	claims, err := s.d.RefreshTokens.Decode(ctx, refreshToken, nil)
	switch {
	case errors.Is(err, domain.ErrTokenExpired):
		return nil, ErrSystemRefreshTokenExpired
	case errors.Is(err, domain.ErrTokenMissing), errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return nil, ErrInvalidSystemRefreshToken
	case err != nil:
		return nil, err
	}
	id, ok := domain.ParseSystemRefreshClaims(claims)
	if !ok {
		return nil, ErrInvalidSystemRefreshToken
	}
	subject, err := s.d.SystemUsers.ByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if subject == nil || subject.Deleted {
		return nil, ErrSystemUserNotFound
	}
	return s.systemTokens(ctx, *subject)
}

func (s *Service) systemTokens(ctx context.Context, subject domain.SystemSubject) (*SystemTokens, error) {
	accessClaims, err := domain.SystemAccessClaims(subject)
	if err != nil {
		return nil, err
	}
	refreshClaims, err := domain.SystemRefreshClaims(subject)
	if err != nil {
		return nil, err
	}
	access, err := s.d.AccessTokens.Encode(ctx, accessClaims)
	if err != nil {
		return nil, err
	}
	refresh, err := s.d.RefreshTokens.Encode(ctx, refreshClaims)
	if err != nil {
		return nil, err
	}
	return &SystemTokens{AccessToken: access, RefreshToken: refresh}, nil
}

type IssuedTemporaryToken struct {
	Token     string
	ExpiresAt time.Time
}

// IssueTemporaryToken issues a temporary token for the system user of an access key.
// As in the Python version, it is stored but no endpoint accepts it yet.
func (s *Service) IssueTemporaryToken(ctx context.Context, accessKey string) (_ *IssuedTemporaryToken, err error) {
	defer derrors.Wrap(&err, "session.Service.IssueTemporaryToken")
	subject, err := s.d.SystemUsers.ByAccessKey(ctx, accessKey)
	if err != nil {
		return nil, err
	}
	if err := domain.SystemUserAvailable(*subject); err != nil {
		return nil, err
	}
	random, err := secret.RandomString(domain.TemporaryTokenSecretRandomLength)
	if err != nil {
		return nil, err
	}
	sec, err := domain.NewTemporaryTokenSecret(random)
	if err != nil {
		return nil, err
	}
	t, err := domain.NewTemporaryToken(sec, subject.ID, s.d.Now())
	if err != nil {
		return nil, err
	}
	if err := s.d.TemporaryTokens.Save(ctx, t); err != nil {
		return nil, err
	}
	return &IssuedTemporaryToken{Token: sec.Reveal(), ExpiresAt: t.ExpiresAt()}, nil
}
