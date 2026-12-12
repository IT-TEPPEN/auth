package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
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

func systemTokens(ctx context.Context, accessTokens port.LegacyAccessTokenCodecPort, refreshTokens port.LegacyRefreshTokenCodecPort,
	subject domain.SystemSubject) (*SystemTokens, error) {
	accessClaims, err := domain.SystemAccessClaims(subject)
	if err != nil {
		return nil, err
	}
	refreshClaims, err := domain.SystemRefreshClaims(subject)
	if err != nil {
		return nil, err
	}
	access, err := accessTokens.Encode(ctx, accessClaims)
	if err != nil {
		return nil, err
	}
	refresh, err := refreshTokens.Encode(ctx, refreshClaims)
	if err != nil {
		return nil, err
	}
	return &SystemTokens{AccessToken: access, RefreshToken: refresh}, nil
}
