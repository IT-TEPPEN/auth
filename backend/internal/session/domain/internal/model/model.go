// Package model は、session のエンティティ（リフレッシュセッション）と、トークンの持ち主（読み取り用の値）、トークンのエラーをまとめる。
// import してよいのは value だけ。
package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// トークンを確かめたときのエラー
var (
	ErrTokenMissing  = errors.New("トークンがありません")
	ErrTokenInvalid  = errors.New("トークンが正しくありません")
	ErrTokenExpired  = errors.New("トークンの期限が切れています")
	ErrTokenAudience = errors.New("トークンの宛先（aud）が違います")
)

// ErrInvalidRefreshSessionID は、セッションを特定する値が揃っていない。
var ErrInvalidRefreshSessionID = errors.New("リフレッシュセッションを特定する値が正しくありません")

// RefreshSessionID は、リフレッシュセッションを特定する値の組（アカウント・セッションを区別する値・宛先）。
type RefreshSessionID struct {
	account  value.AccountID
	key      value.SessionKey
	audience value.Audience
}

// NewRefreshSessionID は組を作る。どれかがゼロ値なら作れない。
func NewRefreshSessionID(account value.AccountID, key value.SessionKey, audience value.Audience) (RefreshSessionID, error) {
	if account.IsZero() || key.IsZero() || audience.IsZero() {
		return RefreshSessionID{}, ErrInvalidRefreshSessionID
	}
	return RefreshSessionID{account: account, key: key, audience: audience}, nil
}

// AccountID はアカウントの ID。
func (id RefreshSessionID) AccountID() value.AccountID { return id.account }

// Key はセッションを区別する値。
func (id RefreshSessionID) Key() value.SessionKey { return id.key }

// Audience はトークンの宛先。
func (id RefreshSessionID) Audience() value.Audience { return id.audience }

// IsZero は、ゼロ値か。
func (id RefreshSessionID) IsZero() bool { return id.account.IsZero() }

// RefreshSession は、有効なリフレッシュトークン（エンティティ）。サインアウトすると消える。
type RefreshSession struct {
	id        RefreshSessionID
	expiresAt time.Time
}

// NewRefreshSession はセッションを作る。
func NewRefreshSession(id RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	if id.IsZero() {
		return RefreshSession{}, ErrInvalidRefreshSessionID
	}
	return RefreshSession{id: id, expiresAt: expiresAt}, nil
}

// ID は、セッションを特定する値の組。
func (s RefreshSession) ID() RefreshSessionID { return s.id }

// ExpiresAt は期限。
func (s RefreshSession) ExpiresAt() time.Time { return s.expiresAt }

// Subject は、アクセストークンの持ち主の情報。ほかのコンテキスト（account・organization）から、ポートを通して受け取る読み取り用の値。
type Subject struct {
	AccountID     value.AccountID
	Email         string
	EmailVerified bool
	IsAdmin       bool
	Profile       *SubjectProfile // ユーザー情報が未登録なら nil
	Organization  *Organization   // 所属していなければ nil
}

// SubjectProfile は、トークンに入れるユーザー情報。
type SubjectProfile struct {
	EmployeeNum string
	LastName    string
	FirstName   string
	PhsNumber   *string
}

// Organization は、トークンに入れる所属組織。
type Organization struct {
	ID       int64
	Name     string
	FullName string // 最上位から所属組織までの名前を空白でつないだもの（所属組織が削除済みなら空）
}
