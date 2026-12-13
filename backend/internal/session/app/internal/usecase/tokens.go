package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// Principal is the user verified by an access token.
type Principal struct {
	AccountID int64
	Email     string
	IsAdmin   bool
	// Claims are returned by the sign-in status endpoint.
	Claims map[string]any
}

func principalFrom(claims map[string]any) *Principal {
	id, _ := domain.Int64Claim(claims, "id")
	email, _ := claims["email"].(string)
	admin, _ := claims["is_admin"].(bool)
	return &Principal{AccountID: id, Email: email, IsAdmin: admin, Claims: claims}
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
	Principal    *Principal
}

// TokenIssuerDeps are what the use cases that issue users' tokens share.
type TokenIssuerDeps struct {
	SubjectReaderPort           port.SubjectReaderPort
	LegacyAccessTokenCodecPort  port.LegacyAccessTokenCodecPort
	LegacyRefreshTokenCodecPort port.LegacyRefreshTokenCodecPort
	RefreshSessionRepository    domain.RefreshSessionRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type tokenIssuer struct{ deps TokenIssuerDeps }

func (i tokenIssuer) now() time.Time {
	if i.deps.Now == nil {
		return time.Now()
	}
	return i.deps.Now()
}

// refreshSession is a refresh session with the full lifetime.
func (i tokenIssuer) refreshSession(id domain.RefreshSessionID) (domain.RefreshSession, error) {
	return domain.NewRefreshSession(id, i.now().Add(i.deps.LegacyRefreshTokenCodecPort.Lifetime()))
}

// issueFor issues an access token for aud and a refresh token for a new session made by newSession.
func (i tokenIssuer) issueFor(ctx context.Context, id domain.AccountID, aud domain.Audience,
	newSession func(domain.RefreshSessionID) (domain.RefreshSession, error)) (*Tokens, error) {
	subject, err := i.deps.SubjectReaderPort.Subject(ctx, id)
	if err != nil {
		return nil, err
	}
	// A deactivated account's sessions are revoked when it is deactivated; this also stops a session
	// saved by a refresh that ran at the same moment (ADR-013).
	if subject == nil || subject.Deactivated {
		return nil, ErrRefreshSessionNotFound
	}
	access, err := i.deps.LegacyAccessTokenCodecPort.Encode(ctx, domain.AccessClaims(*subject, aud))
	if err != nil {
		return nil, err
	}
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
	session, err := newSession(sid)
	if err != nil {
		return nil, err
	}
	if err := i.deps.RefreshSessionRepository.Save(ctx, session); err != nil {
		return nil, err
	}
	refresh, err := i.deps.LegacyRefreshTokenCodecPort.Encode(ctx, domain.RefreshClaims(session))
	if err != nil {
		return nil, err
	}
	claims, err := i.deps.LegacyAccessTokenCodecPort.Decode(ctx, access, &aud)
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: access, RefreshToken: refresh, Principal: principalFrom(claims)}, nil
}

// validSession checks a refresh token and returns its session for aud, which must exist and not be expired.
func (i tokenIssuer) validSession(ctx context.Context, raw string, aud domain.Audience) (domain.RefreshSessionID, error) {
	claims, err := i.deps.LegacyRefreshTokenCodecPort.Decode(ctx, raw, nil)
	if err != nil {
		return domain.RefreshSessionID{}, ErrInvalidRefreshToken
	}
	sid, ok := domain.ParseRefreshClaims(claims, aud)
	if !ok {
		return domain.RefreshSessionID{}, ErrInvalidRefreshToken
	}
	exists, err := i.deps.RefreshSessionRepository.Exists(ctx, sid)
	if err != nil {
		return domain.RefreshSessionID{}, err
	}
	if !exists {
		return domain.RefreshSessionID{}, ErrRefreshSessionNotFound
	}
	return sid, nil
}
