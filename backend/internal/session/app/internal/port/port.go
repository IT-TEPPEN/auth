// Package port は、session のユースケースが使うポート（トークンの署名、持ち主の情報、公開鍵）をまとめる。
// 実装は session/infra と cmd/server（ほかのコンテキストにつなぐもの）。
package port

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// TokenCodec は、1 つの種類のトークン（アクセストークン・リフレッシュトークン）に署名し、確かめる。
// 確かめたときのエラーは domain.ErrToken* で返す。
type TokenCodec interface {
	// Encode は claims に署名する。発行・期限の時刻や jti は Encode が加える。
	Encode(ctx context.Context, claims map[string]any) (string, error)
	// Decode は、署名と期限を確かめて中身を返す。audience が nil でなければ aud も確かめる
	// （リフレッシュトークンには aud がないので nil で確かめる）。
	Decode(ctx context.Context, raw string, audience *domain.Audience) (map[string]any, error)
	// Peek は、署名も期限も確かめずに中身を読む（サインアウトで、無効にするセッションを知るため）。
	Peek(raw string) (map[string]any, error)
	// Lifetime はトークンの有効期間。
	Lifetime() time.Duration
}

// SubjectReader は、トークンの持ち主の情報を読む（account・organization コンテキストにつなぐポート）。
type SubjectReader interface {
	// Subject は持ち主の情報を返す。アカウントがなければ nil。
	Subject(ctx context.Context, id domain.AccountID) (*domain.Subject, error)
}

// JWK は、アクセストークンを検証するための公開鍵（JWKS で公開する形）。
type JWK struct {
	Use string `json:"use"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
}

// KeySet は、検証に使える公開鍵の一覧を返す。
type KeySet interface {
	JWKS(ctx context.Context) ([]JWK, error)
}
