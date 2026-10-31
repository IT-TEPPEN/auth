// Package model は、session のエンティティと値（リフレッシュセッション、トークンの持ち主）と、トークンのエラーをまとめる。
// domain/internal のほかのパッケージは import しない。
package model

import (
	"errors"
	"time"
)

// DefaultAudience は、このアプリ自身のトークンの aud。
const DefaultAudience = "authentication"

// トークンを確かめたときのエラー
var (
	ErrTokenMissing  = errors.New("トークンがありません")
	ErrTokenInvalid  = errors.New("トークンが正しくありません")
	ErrTokenExpired  = errors.New("トークンの期限が切れています")
	ErrTokenAudience = errors.New("トークンの宛先（aud）が違います")
)

// AccountID は、トークンの持ち主のアカウントの ID（account コンテキストの ID の値）。
type AccountID int64

// RefreshSession は、有効なリフレッシュトークン。サインアウトすると消える。
type RefreshSession struct {
	accountID AccountID
	key       string // リフレッシュトークンに入れる、セッションを区別する値
	audience  string
	expiresAt time.Time
}

// NewRefreshSession はセッションを作る。key はランダムな値。
func NewRefreshSession(id AccountID, key, audience string, expiresAt time.Time) (RefreshSession, error) {
	if id <= 0 || key == "" || audience == "" {
		return RefreshSession{}, errors.New("リフレッシュセッションの値が正しくありません")
	}
	return RefreshSession{accountID: id, key: key, audience: audience, expiresAt: expiresAt}, nil
}

// AccountID はアカウントの ID。
func (s RefreshSession) AccountID() AccountID { return s.accountID }

// Key はセッションを区別する値。
func (s RefreshSession) Key() string { return s.key }

// Audience はトークンの宛先。
func (s RefreshSession) Audience() string { return s.audience }

// ExpiresAt は期限。
func (s RefreshSession) ExpiresAt() time.Time { return s.expiresAt }

// Subject は、アクセストークンの持ち主の情報。ほかのコンテキスト（account・organization）から、ポートを通して受け取る読み取り用の値。
type Subject struct {
	AccountID     AccountID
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
