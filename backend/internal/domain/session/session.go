// Package session は、サインイン状態（トークンとリフレッシュセッション）に関するドメインの知識をまとめる。
package session

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
)

// DefaultAudience は、このアプリ自身のトークンの aud。
const DefaultAudience = "authentication"

// RefreshSession は、有効なリフレッシュトークン。サインアウトすると消える。
type RefreshSession struct {
	AccountID account.ID
	Key       string // リフレッシュトークンに入れる、セッションを区別する値
	Audience  string
	ExpiresAt time.Time
}

// Repository はリフレッシュセッションを保存する。
type Repository interface {
	Save(ctx context.Context, s RefreshSession) error
	Exists(ctx context.Context, id account.ID, key, audience string) (bool, error)
	Delete(ctx context.Context, id account.ID, key, audience string) error
}

// Organization は、アクセストークンに入れる所属組織。
type Organization struct {
	ID       int64
	Name     string
	FullName string // 最上位から所属組織までの名前を空白でつないだもの（所属組織が削除済みなら空）
}

// Subject は、アクセストークンの持ち主。
type Subject struct {
	Account      *account.Account
	Organization *Organization // 所属していなければ nil
}

// Subjects は、アクセストークンに入れる情報を読む。
type Subjects interface {
	// Find は、アカウントと所属組織を返す。アカウントがなければ nil。
	Find(ctx context.Context, id account.ID) (*Subject, error)
}

// AccessClaims は、アクセストークンの中身（Python 版と同じ項目）。
//
// ユーザー情報が未登録なら、氏名・社員番号・管理者・組織の項目を入れない。
// 発行の時刻（iat・exp）や jti などは、署名するときに加える。
func AccessClaims(s *Subject, audience string) map[string]any {
	a := s.Account
	c := map[string]any{
		"id":          int64(a.ID),
		"email":       a.Email.String(),
		"validated":   a.EmailVerified,
		"aud":         audience,
		"initialized": a.Initialized(),
	}
	if !a.Initialized() {
		return c
	}
	p := a.Profile
	var phs *string
	if p.PhsNumber != nil {
		v := p.PhsNumber.String()
		phs = &v
	}
	c["employee_num"] = p.EmployeeNum.String()
	c["last_name"] = p.LastName.String()
	c["first_name"] = p.FirstName.String()
	c["name"] = p.LastName.String() + " " + p.FirstName.String()
	c["phs_number"] = phs
	c["is_admin"] = a.IsAdmin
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
