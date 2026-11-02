package usecase

import "errors"

// httpapi maps these errors to HTTP responses.
var (
	ErrNotSignedIn            = errors.New("トークンがありません")
	ErrInvalidAccessToken     = errors.New("アクセストークンが正しくありません")
	ErrAccessTokenExpired     = errors.New("アクセストークンの期限が切れています")
	ErrInvalidRefreshToken    = errors.New("リフレッシュトークンが正しくありません")
	ErrRefreshSessionNotFound = errors.New("有効なリフレッシュセッションがありません")
)
