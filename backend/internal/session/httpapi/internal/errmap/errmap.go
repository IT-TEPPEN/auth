// Package errmap maps session errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

var errorCodes = []httpx.ErrorCode{
	{Err: app.ErrNotSignedIn, Status: http.StatusUnauthorized, Code: "UTK102", Message: "トークンがありません。"},
	{Err: app.ErrRefreshSessionNotFound, Status: http.StatusUnauthorized, Code: "UTK104", Message: "有効なリフレッシュトークンが見つかりませんでした。"},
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
	{Err: app.ErrInvalidRefreshToken, Status: http.StatusUnauthorized, Code: "UTK303", Message: "Refresh Tokenのエラーが発生しました。"},

	// System users (/api/v2): an invalid refresh token is 400 and an expired one 401.
	{Err: app.ErrInvalidAccessKey, Status: http.StatusBadRequest, Code: "USU203", Message: "指定されたアクセスキーは無効です"},
	{Err: app.ErrSystemUserNotFound, Status: http.StatusBadRequest, Code: "USU004", Message: "指定されたIDのシステムユーザは存在しません。"},
	{Err: app.ErrInvalidSystemRefreshToken, Status: http.StatusBadRequest, Code: "UTK301", Message: "Refresh Tokenが不正です。"},
	{Err: app.ErrSystemRefreshTokenExpired, Status: http.StatusUnauthorized, Code: "UTK304", Message: "Refresh Tokenの期限が切れています。"},
	{Err: domain.ErrSystemUserUnavailable, Status: http.StatusBadRequest, Code: "UTK502", Message: "トークンを生成する対象のシステムユーザが見つかりません。"},
	{Err: domain.ErrNoApplication, Status: http.StatusBadRequest, Code: "UTK503", Message: "トークンを生成する対象のシステムユーザが利用するアプリケーションを指定していません。"},
}

// Write responds 500 for unmapped errors.
func Write(c *gin.Context, err error) { httpx.WriteError(c, err, errorCodes) }
