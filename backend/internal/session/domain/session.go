// Package domain は、session コンテキスト（サインイン状態: トークンとリフレッシュセッション）のドメインの知識をまとめる。
package domain

import (
	"context"
	"errors"
	"time"
)

// DefaultAudience は、このアプリ自身のトークンの aud。
const DefaultAudience = "authentication"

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

// Repository はリフレッシュセッションを保存する。
type Repository interface {
	Save(ctx context.Context, s RefreshSession) error
	Exists(ctx context.Context, id AccountID, key, audience string) (bool, error)
	Delete(ctx context.Context, id AccountID, key, audience string) error
}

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

// AccessClaims は、アクセストークンの中身（Python 版と同じ項目）。
//
// ユーザー情報が未登録なら、氏名・社員番号・管理者・組織の項目を入れない。
// 発行の時刻（iat・exp）や jti などは、署名するときに加える。
func AccessClaims(s Subject, audience string) map[string]any {
	c := map[string]any{
		"id":          int64(s.AccountID),
		"email":       s.Email,
		"validated":   s.EmailVerified,
		"aud":         audience,
		"initialized": s.Profile != nil,
	}
	p := s.Profile
	if p == nil {
		return c
	}
	c["employee_num"] = p.EmployeeNum
	c["last_name"] = p.LastName
	c["first_name"] = p.FirstName
	c["name"] = p.LastName + " " + p.FirstName
	c["phs_number"] = p.PhsNumber
	c["is_admin"] = s.IsAdmin
	// 所属がないときは、組織名は null ではなく空文字（Python 版と同じ）
	c["organization_id"] = nil
	c["organization_name"] = ""
	c["organization_full_name"] = ""
	if o := s.Organization; o != nil {
		c["organization_id"] = o.ID
		c["organization_name"] = o.Name
		c["organization_full_name"] = o.FullName
	}
	return c
}
