// Package usecase は、session のユースケース（トークンの発行・確認・リフレッシュ・サインアウト、JWKS）と、そのエラーをまとめる。
// import してよいのは、domain（入り口）・port・platform/secret だけ。
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// Deps は Service が使うもの。
type Deps struct {
	Sessions      domain.Repository
	Subjects      port.SubjectReader
	AccessTokens  port.TokenCodec
	RefreshTokens port.TokenCodec
	AccessKeys    port.KeySet
	// Now は今の時刻（テストで差し替える）。nil なら time.Now。
	Now func() time.Time
}

// Service は session のユースケース。
type Service struct{ d Deps }

// NewService は Service を作る。
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{d: d}
}

// Principal は、アクセストークンで確かめた、操作する人。
type Principal struct {
	AccountID int64
	Email     string
	IsAdmin   bool
	// Claims はアクセストークンの中身（サインイン状態の応答に使う）。
	Claims map[string]any
}

func principalFrom(claims map[string]any) *Principal {
	id, _ := domain.Int64Claim(claims, "id")
	email, _ := claims["email"].(string)
	admin, _ := claims["is_admin"].(bool)
	return &Principal{AccountID: id, Email: email, IsAdmin: admin, Claims: claims}
}

// Tokens は発行したトークン。
type Tokens struct {
	AccessToken  string
	RefreshToken string
	Principal    *Principal
}

// Issue は、このアプリ用のアクセストークンとリフレッシュトークンを発行する。
func (s *Service) Issue(ctx context.Context, accountID int64) (*Tokens, error) {
	id, err := domain.NewAccountID(accountID)
	if err != nil {
		return nil, err
	}
	return s.issue(ctx, id)
}

func (s *Service) issue(ctx context.Context, id domain.AccountID) (*Tokens, error) {
	aud := domain.DefaultAudience()
	subject, err := s.d.Subjects.Subject(ctx, id)
	if err != nil {
		return nil, err
	}
	if subject == nil {
		return nil, ErrRefreshSessionNotFound
	}
	access, err := s.d.AccessTokens.Encode(ctx, domain.AccessClaims(*subject, aud))
	if err != nil {
		return nil, err
	}
	// リフレッシュセッションは、ランダムな値で区別する
	raw, err := secret.RandomString(32)
	if err != nil {
		return nil, err
	}
	key, err := domain.NewSessionKey(raw)
	if err != nil {
		return nil, err
	}
	sid, err := domain.NewRefreshSessionID(id, key, aud)
	if err != nil {
		return nil, err
	}
	rs, err := domain.NewRefreshSession(sid, s.d.Now().Add(s.d.RefreshTokens.Lifetime()))
	if err != nil {
		return nil, err
	}
	if err := s.d.Sessions.Save(ctx, rs); err != nil {
		return nil, err
	}
	refresh, err := s.d.RefreshTokens.Encode(ctx, domain.RefreshClaims(rs))
	if err != nil {
		return nil, err
	}
	claims, err := s.d.AccessTokens.Decode(ctx, access, &aud)
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: access, RefreshToken: refresh, Principal: principalFrom(claims)}, nil
}

// Authenticate は、アクセストークンを確かめて、操作する人を返す。audience が空ならこのアプリ用として確かめる。
func (s *Service) Authenticate(ctx context.Context, raw, audience string) (*Principal, error) {
	aud := domain.DefaultAudience()
	if audience != "" {
		var err error
		if aud, err = domain.NewAudience(audience); err != nil {
			return nil, err
		}
	}
	claims, err := s.d.AccessTokens.Decode(ctx, raw, &aud)
	switch {
	case err == nil:
		return principalFrom(claims), nil
	case errors.Is(err, domain.ErrTokenMissing):
		return nil, ErrNotSignedIn
	case errors.Is(err, domain.ErrTokenExpired):
		return nil, ErrAccessTokenExpired
	case errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return nil, ErrInvalidAccessToken
	default:
		return nil, err
	}
}

// Refresh は、リフレッシュトークンから新しいトークンを発行する。
//
// Python 版と同じく、使ったリフレッシュトークンは期限まで有効なままにする
// （同時に届いた複数のリクエストが、それぞれリフレッシュしても失敗しないように）。
func (s *Service) Refresh(ctx context.Context, raw string) (*Tokens, error) {
	claims, err := s.d.RefreshTokens.Decode(ctx, raw, nil)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	sid, ok := domain.ParseRefreshClaims(claims, domain.DefaultAudience())
	if !ok {
		return nil, ErrInvalidRefreshToken
	}
	exists, err := s.d.Sessions.Exists(ctx, sid)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrRefreshSessionNotFound
	}
	return s.issue(ctx, sid.AccountID())
}

// SignOut は、リフレッシュトークンのセッションを無効にする。
func (s *Service) SignOut(ctx context.Context, raw string) error {
	if raw == "" {
		return ErrNotSignedIn
	}
	claims, err := s.d.RefreshTokens.Peek(raw)
	if err != nil {
		return nil // 無効にするものがない
	}
	sid, ok := domain.ParseRefreshClaims(claims, domain.DefaultAudience())
	if !ok {
		return nil
	}
	return s.d.Sessions.Delete(ctx, sid)
}

// JWKS は、アクセストークンを検証するための公開鍵の一覧を返す。
func (s *Service) JWKS(ctx context.Context) ([]port.JWK, error) {
	return s.d.AccessKeys.JWKS(ctx)
}
