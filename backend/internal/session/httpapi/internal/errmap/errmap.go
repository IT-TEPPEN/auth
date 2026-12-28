// Package errmap maps session errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

var errorCodes = []httpx.ErrorCode{
	{Err: app.ErrNotSignedIn, Status: http.StatusUnauthorized, Code: "UTK102", Message: "トークンがありません。"},
	{Err: app.ErrRefreshSessionNotFound, Status: http.StatusUnauthorized, Code: "UTK104", Message: "有効なリフレッシュトークンが見つかりませんでした。"},
	{Err: app.ErrSignInEnded, Status: http.StatusUnauthorized, Code: "UTK105", Message: "サインインの期限が切れました。もう一度サインインしてください。"},
	{Err: app.ErrInvalidAccessToken, Status: http.StatusUnauthorized, Code: "UTK201", Message: "Access Tokenが不正です。"},
	{Err: app.ErrAccessTokenExpired, Status: http.StatusBadRequest, Code: "UTK202", Message: "Access Tokenの期限が切れています。"},
	{Err: domain.ErrInvalidApplicationAudience, Status: http.StatusBadRequest, Code: "UTK002", Message: "ユースケースが不正です。"},
	{Err: app.ErrNotInitialized, Status: http.StatusForbidden, Code: "UTK401", Message: "トークンの初期化が完了するまでの操作は許可されていません。"},
	// A UAU code, though the session context answers it: clients know it by this code.
	{Err: app.ErrNotAllowedListAll, Status: http.StatusForbidden, Code: "UAU104", Message: "全てのリフレッシュセッションの取得権限がありません。"},
	// Signing keys (/api/v3/signing-keys, ADR-021).
	{Err: app.ErrNotAllowedListSigningKeys, Status: http.StatusForbidden, Code: "USK001", Message: "署名の鍵の一覧を見る権限がありません。"},
	{Err: app.ErrNotAllowedRevokeSigningKey, Status: http.StatusForbidden, Code: "USK002", Message: "署名の鍵を失効させる権限がありません。"},
	{Err: app.ErrNotAllowedRotateSigningKeys, Status: http.StatusForbidden, Code: "USK003", Message: "署名の鍵を入れ替える権限がありません。"},
	{Err: domain.ErrUnknownSigningKey, Status: http.StatusNotFound, Code: "USK004", Message: "指定された署名の鍵はありません。"},
	{Err: domain.ErrKeyNotRevocable, Status: http.StatusConflict, Code: "USK005", Message: "退役・失効した署名の鍵は失効させられません。"},
	{Err: domain.ErrNoNextKey, Status: http.StatusConflict, Code: "USK006", Message: "次の署名の鍵がありません。"},
	{Err: app.ErrAuthorizationRequestNotFound, Status: http.StatusNotFound, Code: "UAZ001", Message: "サインインの要求の期限が切れたか、もう使われました。アプリからやり直してください。"},
	{Err: app.ErrAppNotAuthorized, Status: http.StatusNotFound, Code: "UAZ002", Message: "このアプリは、もうあなたの代わりに動けません。"},
	{Err: app.ErrInvalidRefreshToken, Status: http.StatusUnauthorized, Code: "UTK303", Message: "Refresh Tokenのエラーが発生しました。"},
}

// bearerErrorCodes answer a call with an access token in the Authorization header. An expired token
// is 401 here (RFC 6750 §3.1); in the cookie it stays 400, on which the screens refresh it.
var bearerErrorCodes = []httpx.ErrorCode{
	{Err: app.ErrInvalidAccessToken, Status: http.StatusUnauthorized, Code: "UTK201", Message: "Access Tokenが不正です。"},
	{Err: app.ErrAccessTokenExpired, Status: http.StatusUnauthorized, Code: "UTK202", Message: "Access Tokenの期限が切れています。"},
	// Where only an access token is taken, a call with none, or with one of the legacy format.
	{Err: app.ErrNotStandardFormat, Status: http.StatusUnauthorized, Code: "UTK203", Message: "標準形式の Access Token が要ります。"},
	{Err: app.ErrNotAllowedOperation, Status: http.StatusForbidden, Code: "UTK402", Message: "Access Tokenに必要なスコープがありません。"},
}

// WriteBearer adds the challenge of RFC 6750 §3 to its 401 and 403.
func WriteBearer(c *gin.Context, err error, operation app.Operation) {
	switch {
	case errors.Is(err, app.ErrNotStandardFormat):
		c.Header("WWW-Authenticate", `Bearer`)
	case errors.Is(err, app.ErrInvalidAccessToken), errors.Is(err, app.ErrAccessTokenExpired):
		c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
	case errors.Is(err, app.ErrNotAllowedOperation):
		c.Header("WWW-Authenticate", `Bearer error="insufficient_scope", scope="`+operation.Scope()+`"`)
	}
	httpx.WriteError(c, err, bearerErrorCodes)
}

// Write responds 500 for unmapped errors.
func Write(c *gin.Context, err error) { httpx.WriteError(c, err, errorCodes) }
