package usecase

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// httpapi maps these errors to HTTP responses.
var (
	ErrNotSignedIn            = errors.New("トークンがありません")
	ErrInvalidAccessToken     = errors.New("アクセストークンが正しくありません")
	ErrAccessTokenExpired     = errors.New("アクセストークンの期限が切れています")
	ErrInvalidRefreshToken    = errors.New("リフレッシュトークンが正しくありません")
	ErrRefreshSessionNotFound = domain.ErrRefreshSessionNotFound
	// ErrNotInitialized: tokens for other applications need a registered profile.
	ErrNotInitialized    = errors.New("ユーザー情報が登録されていません")
	ErrNotAllowedListAll = errors.New("すべてのリフレッシュセッションを見る権限がありません")
	// ErrNotAllowedListSigningKeys: the signing keys are listed to administrators only.
	ErrNotAllowedListSigningKeys = errors.New("署名の鍵の一覧を見る権限がありません")
	// ErrNotImplemented: the use case has its shape but not its logic yet (httpapi does not call it).
	ErrNotImplemented = errors.New("まだ作っていません")
)
