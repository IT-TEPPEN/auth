// Package claims は、トークンの中身（アクセストークン・リフレッシュトークンに入れる項目）の決まりをまとめる。
// import してよいのは model だけ。
package claims

import "github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"

// AccessClaims は、アクセストークンの中身（Python 版と同じ項目）。
//
// ユーザー情報が未登録なら、氏名・社員番号・管理者・組織の項目を入れない。
// 発行の時刻（iat・exp）や jti などは、署名するときに加える。
func AccessClaims(s model.Subject, audience string) map[string]any {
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

// RefreshClaims は、リフレッシュトークンの中身。
func RefreshClaims(s model.RefreshSession) map[string]any {
	return map[string]any{"id": int64(s.AccountID()), "key": s.Key()}
}

// ParseRefreshClaims は、リフレッシュトークンの中身から、セッションを区別する値を読む。
func ParseRefreshClaims(c map[string]any) (id model.AccountID, key string, ok bool) {
	n, okID := Int64Claim(c, "id")
	key, okKey := c["key"].(string)
	return model.AccountID(n), key, okID && okKey && n > 0
}

// Int64Claim は、トークンの中身の数値を読む（JSON の数値は float64 になる）。
func Int64Claim(c map[string]any, name string) (int64, bool) {
	switch v := c[name].(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}
