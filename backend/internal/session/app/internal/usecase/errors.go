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
	// ErrSignInEnded: with OIDC_ENABLED, the sign-in cookie is missing, or its sign-in has ended or
	// expired (ADR-027 §2·3). The user enters the password again.
	ErrSignInEnded = errors.New("サインインし直してください")
	// ErrNotInitialized: tokens for other applications need a registered profile.
	ErrNotInitialized = errors.New("ユーザー情報が登録されていません")
	// ErrInvalidAssertion: no approved app signed the assertion with its key.
	ErrInvalidAssertion = errors.New("assertion を確かめられません")
	// ErrSystemUserNotUsable: it is not the app's, or it is deactivated or deleted.
	ErrSystemUserNotUsable = errors.New("このシステムユーザーのトークンは取れません")
	ErrUnknownResource     = errors.New("resource の API がありません")
	// ErrScopeNotAssigned: the system user does not have the scope, or the app may not use it now.
	ErrScopeNotAssigned = errors.New("システムユーザーが使えないスコープです")
	// ErrNotStandardFormat: nothing about the token is checked, so the caller can treat it as before.
	ErrNotStandardFormat = errors.New("標準形式のアクセストークンではありません")
	// ErrNotAllowedOperation: the access token lacks the operation's scope.
	ErrNotAllowedOperation = errors.New("アクセストークンにスコープがありません")
	ErrNotAllowedListAll   = errors.New("すべてのリフレッシュセッションを見る権限がありません")
	// ErrNotAllowedListSigningKeys: the signing keys are listed to administrators only.
	ErrNotAllowedListSigningKeys   = errors.New("署名の鍵の一覧を見る権限がありません")
	ErrNotAllowedRevokeSigningKey  = errors.New("署名の鍵を失効させる権限がありません")
	ErrNotAllowedRotateSigningKeys = errors.New("署名の鍵を入れ替える権限がありません")
)
