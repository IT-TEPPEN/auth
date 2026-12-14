// Package errmap maps client errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrAPINotFound, Status: http.StatusNotFound, Code: "UAP001", Message: "指定された API はありません。"},
}

// Write responds 500 for unmapped errors.
func Write(c *gin.Context, err error) { httpx.WriteError(c, err, errorCodes) }
