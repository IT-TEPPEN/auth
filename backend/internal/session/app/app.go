// Package app は、session コンテキストのアプリケーション層の、外に公開する入り口。
//
//	internal/port     ポート（トークンの署名、トークンの持ち主の情報、公開鍵）
//	internal/usecase  ユースケースとエラー
package app

import (
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/usecase"
)

// ---- ポート ----

type (
	TokenCodec    = port.TokenCodec
	SubjectReader = port.SubjectReader
	KeySet        = port.KeySet
	JWK           = port.JWK
)

// ---- ユースケース ----

type (
	Service   = usecase.Service
	Deps      = usecase.Deps
	Principal = usecase.Principal
	Tokens    = usecase.Tokens
)

// NewService はユースケースを作る。
func NewService(d Deps) *Service { return usecase.NewService(d) }

// ---- エラー ----

var (
	ErrNotSignedIn            = usecase.ErrNotSignedIn
	ErrInvalidAccessToken     = usecase.ErrInvalidAccessToken
	ErrAccessTokenExpired     = usecase.ErrAccessTokenExpired
	ErrInvalidRefreshToken    = usecase.ErrInvalidRefreshToken
	ErrRefreshSessionNotFound = usecase.ErrRefreshSessionNotFound
)
