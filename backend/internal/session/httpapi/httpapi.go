// Package httpapi は、session コンテキストの HTTP の層の、外に公開する入り口。
//
//	internal/handler  エンドポイントと、サインインを確かめるミドルウェア、トークンの Cookie
//	internal/errmap   エラーを API の契約（UTK のコード）に変換する
package httpapi

import (
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/handler"
)

// Handler は session の HTTP の入り口。Register で API を登録し、
// RequireSignIn・RequireAccessToken・StartSession をほかのコンテキストに渡す。
type Handler = handler.Handler

// NewHandler は Handler を作る。
func NewHandler(svc *app.Service) *Handler { return handler.NewHandler(svc) }
