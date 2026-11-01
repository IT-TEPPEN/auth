// Package infra は、organization コンテキストのインフラ層の、外に公開する入り口。
//
//	internal/postgres  リポジトリ（organizations）
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/organization/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// Names は app.NameReader の実装。
type Names = postgres.Names

// NewNames は Names を作る。
func NewNames(db *database.DB) *Names { return postgres.NewNames(db) }
