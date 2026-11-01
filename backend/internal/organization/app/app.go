// Package app は、organization コンテキストのアプリケーション層の、外に公開する入り口。
//
//	internal/port     ポート（組織の名前を読む）
//	internal/usecase  ユースケース
package app

import (
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/usecase"
)

type (
	Names      = port.Names
	NameReader = port.NameReader
	Service    = usecase.Service
)

// NewService はユースケースを作る。
func NewService(names NameReader) *Service { return usecase.NewService(names) }
