// Package errmap maps session errors to the API contract (status, error code and message of the Python version).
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
	// The Python version answers this from its authentication use case, hence the UAU code.
	{Err: app.ErrNotAllowedListAll, Status: http.StatusForbidden, Code: "UAU104", Message: "全てのリフレッシュセッションの取得権限がありません。"},
	{Err: app.ErrInvalidRefreshToken, Status: http.StatusUnauthorized, Code: "UTK303", Message: "Refresh Tokenのエラーが発生しました。"},
}

// Write responds 500 for unmapped errors.
func Write(c *gin.Context, err error) { httpx.WriteError(c, err, errorCodes) }
