// Package httpapi は、account コンテキストの HTTP の層の、外に公開する入り口。
//
//	internal/handler  エンドポイント（/api/auth のうち account の分）
//	internal/errmap   エラーを API の契約（UAU・UUI のコード）に変換する
package httpapi

import (
	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/httpapi/internal/handler"
)

type (
	// Handler は account の HTTP の入り口。Register で API を登録する。
	Handler = handler.Handler
	// SessionStarter は、トークンを発行して Cookie に書くポート（session コンテキストにつなぐ）。
	SessionStarter = handler.SessionStarter
	// Guards は、サインインを確かめるミドルウェア（session コンテキストにつなぐ）。
	Guards = handler.Guards
)

// NewHandler は Handler を作る。
func NewHandler(svc *app.Service, sessions SessionStarter, guards Guards) *Handler {
	return handler.NewHandler(svc, sessions, guards)
}
