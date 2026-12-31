package app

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
	ErrTooManyResources    = errors.New("resource が多すぎます")
	// ErrScopeNotAssigned: the system user does not have the scope, or the app may not use it now.
	ErrScopeNotAssigned = errors.New("システムユーザーが使えないスコープです")
	// ErrInvalidAuthorizationDetails: they do not say what the token allows at the API, and from where.
	ErrInvalidAuthorizationDetails = errors.New("authorization_details が正しくありません")
	// ErrNotStandardFormat: nothing about the token is checked, so the caller can treat it as before.
	ErrNotStandardFormat = errors.New("標準形式のアクセストークンではありません")
	// ErrNotAllowedOperation: the access token lacks the operation's scope.
	ErrNotAllowedOperation = errors.New("アクセストークンにスコープがありません")
	ErrNotAllowedListAll   = errors.New("すべてのリフレッシュセッションを見る権限がありません")
	// ErrNotAllowedListSigningKeys: the signing keys are listed to administrators only.
	ErrNotAllowedListSigningKeys   = errors.New("署名の鍵の一覧を見る権限がありません")
	ErrNotAllowedRevokeSigningKey  = errors.New("署名の鍵を失効させる権限がありません")
	ErrNotAllowedRotateSigningKeys = errors.New("署名の鍵を入れ替える権限がありません")

	// ErrUnknownClient: no app has the client_id, or it has no SSO settings. The user is not sent back
	// to the redirect_uri, which nothing vouches for.
	ErrUnknownClient = errors.New("client_id のアプリは SSO を使えません")
	// ErrRedirectURINotRegistered: the app did not register the redirect_uri (compared exactly).
	ErrRedirectURINotRegistered = errors.New("redirect_uri はアプリに登録されていません")
	// ErrIDTokenHintRequired, ErrIDTokenHintInvalid: the sign-out request names no ID token this
	// server gave the app, so nothing vouches that the app sent it (RP-Initiated Logout).
	ErrIDTokenHintRequired = errors.New("id_token_hint を送ってください")
	ErrIDTokenHintInvalid  = errors.New("id_token_hint が正しくありません")
	// ErrPostLogoutRedirectURINotRegistered: compared exactly, as redirect_uri is.
	ErrPostLogoutRedirectURINotRegistered = errors.New("post_logout_redirect_uri はアプリに登録されていません")
	// ErrClientStopped: an administrator stopped the app (ADR-026 §4).
	ErrClientStopped = errors.New("アプリは管理者が止めています")
	// ErrConsentRequired: prompt=none, and the person would have to allow the app on the consent screen.
	ErrConsentRequired = errors.New("アプリに渡すものを、本人がまだ許していません")
	// ErrLoginRequired: prompt=none, and the user would have to sign in.
	ErrLoginRequired = errors.New("サインインしていません")
	// ErrInvalidPrompt: prompt=none goes alone (OIDC Core §3.1.2.1).
	ErrInvalidPrompt                = errors.New("prompt=none は、ほかの値と一緒に使えません")
	ErrAuthorizationRequestNotFound = domain.ErrAuthorizationRequestNotFound
	// ErrAppNotAuthorized: the person allows the app nothing, and it has no refresh token of theirs.
	ErrAppNotAuthorized = errors.New("アプリは、あなたの代わりに動けません")
	// ErrClientNotAuthenticated: the client_secret is wrong, a public app sent one, or the client_id
	// is unknown (RFC 6749 §5.2 invalid_client).
	ErrClientNotAuthenticated = errors.New("アプリを確かめられません")
	// ErrAuthorizationCodeInvalid: see domain; also when the person's sign-in has ended since.
	ErrAuthorizationCodeInvalid = domain.ErrAuthorizationCodeInvalid
	ErrAuthorizationCodeReused  = domain.ErrAuthorizationCodeReused
	// ErrRefreshTokenInvalid: see domain; also when the person's sign-in has ended since, or the
	// person was deactivated.
	ErrRefreshTokenInvalid = domain.ErrRefreshTokenInvalid
	ErrRefreshTokenReused  = domain.ErrRefreshTokenReused
	ErrScopeNotGranted     = domain.ErrScopeNotGranted
	ErrAPINotGranted       = domain.ErrAPINotGranted
	ErrTooManyActors       = domain.ErrTooManyActors
	// ErrPublicClient: only an app with a client_secret may trade access tokens (ADR-010 §2.1).
	ErrPublicClient = errors.New("client_secret のないアプリは、アクセストークンを交換できません")
	// ErrSubjectTokenInvalid: it is no access token the app got for a person, or what the app was
	// allowed with it has ended.
	ErrSubjectTokenInvalid = errors.New("交換できないアクセストークンです")
)
