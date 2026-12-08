// Package usecase issues, verifies, refreshes and revokes tokens.
// It may import only domain, port and the platform packages ADR-007 allows (secret, derrors, audit).
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type Deps struct {
	Tx            port.Transactor
	Audit         port.AuditLog
	Sessions      domain.Repository
	Subjects      port.SubjectReader
	AccessTokens  port.TokenCodec
	RefreshTokens port.TokenCodec
	AccessKeys    port.KeySet
	// Applications may receive tokens for other applications (empty: all of them).
	Applications domain.ApplicationAllowlist
	// Listings reads refresh sessions for the session lists.
	Listings port.SessionListing
	// SystemUsers and TemporaryTokens serve the system users' tokens (/api/v2).
	SystemUsers     port.SystemUserDirectory
	TemporaryTokens domain.TemporaryTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type Service struct{ d Deps }

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{d: d}
}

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

func (s *Service) Issue(ctx context.Context, accountID int64) (_ *Tokens, err error) {
	defer derrors.Wrap(&err, "session.Service.Issue")
	id, err := domain.NewAccountID(accountID)
	if err != nil {
		return nil, err
	}
	return s.issue(ctx, id)
}

func (s *Service) issue(ctx context.Context, id domain.AccountID) (*Tokens, error) {
	aud := domain.DefaultAudience()
	return s.issueFor(ctx, id, aud, func(sid domain.RefreshSessionID) (domain.RefreshSession, error) {
		return domain.NewRefreshSession(sid, s.d.Now().Add(s.d.RefreshTokens.Lifetime()))
	})
}

// issueFor issues an access token for aud and a refresh token for a new session made by newSession.
func (s *Service) issueFor(ctx context.Context, id domain.AccountID, aud domain.Audience,
	newSession func(domain.RefreshSessionID) (domain.RefreshSession, error)) (*Tokens, error) {
	subject, err := s.d.Subjects.Subject(ctx, id)
	if err != nil {
		return nil, err
	}
	// A deactivated account's sessions are revoked when it is deactivated; this also stops a session
	// saved by a refresh that ran at the same moment (ADR-013).
	if subject == nil || subject.Deactivated {
		return nil, ErrRefreshSessionNotFound
	}
	access, err := s.d.AccessTokens.Encode(ctx, domain.AccessClaims(*subject, aud))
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
	rs, err := newSession(sid)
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

// Authenticate accepts only users' access tokens (ADR-020). An empty audience means this application.
func (s *Service) Authenticate(ctx context.Context, raw, audience string) (_ *Principal, err error) {
	defer derrors.Wrap(&err, "session.Service.Authenticate")
	aud := domain.DefaultAudience()
	if audience != "" {
		var err error
		if aud, err = domain.NewAudience(audience); err != nil {
			return nil, err
		}
	}
	claims, err := s.d.AccessTokens.Decode(ctx, raw, &aud)
	switch {
	case err == nil && !domain.IsUserAccessClaims(claims):
		return nil, ErrInvalidAccessToken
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

// As in the Python version, a used refresh token stays valid until it expires,
// so concurrent requests that refresh with the same token all succeed.
func (s *Service) Refresh(ctx context.Context, raw string) (_ *Tokens, err error) {
	defer derrors.Wrap(&err, "session.Service.Refresh")
	sid, err := s.validSession(ctx, raw, domain.DefaultAudience())
	if err != nil {
		return nil, err
	}
	return s.issue(ctx, sid.AccountID())
}

// RevokeAll deletes every refresh session of the account, for this application and the others.
// The account context calls it when the account is deactivated and records the event itself.
func (s *Service) RevokeAll(ctx context.Context, accountID int64) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.Service.RevokeAll")
	id, err := domain.NewAccountID(accountID)
	if err != nil {
		return 0, err
	}
	return s.d.Sessions.DeleteAll(ctx, id)
}

func (s *Service) SignOut(ctx context.Context, raw string) (err error) {
	defer derrors.Wrap(&err, "session.Service.SignOut")
	if raw == "" {
		return ErrNotSignedIn
	}
	claims, err := s.d.RefreshTokens.Peek(ctx, raw)
	if err != nil {
		return nil // nothing to revoke
	}
	sid, ok := domain.ParseRefreshClaims(claims, domain.DefaultAudience())
	if !ok {
		return nil
	}
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		deleted, err := s.d.Sessions.Delete(ctx, sid)
		if err != nil || !deleted {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.UserActor(sid.AccountID().Int64()), Action: actionSignOut,
			Target: sessionTarget(sid.Key()), Result: audit.Success,
		})
	})
}

// validSession checks a refresh token and returns its session for aud, which must exist and not be expired.
func (s *Service) validSession(ctx context.Context, raw string, aud domain.Audience) (domain.RefreshSessionID, error) {
	claims, err := s.d.RefreshTokens.Decode(ctx, raw, nil)
	if err != nil {
		return domain.RefreshSessionID{}, ErrInvalidRefreshToken
	}
	sid, ok := domain.ParseRefreshClaims(claims, aud)
	if !ok {
		return domain.RefreshSessionID{}, ErrInvalidRefreshToken
	}
	exists, err := s.d.Sessions.Exists(ctx, sid)
	if err != nil {
		return domain.RefreshSessionID{}, err
	}
	if !exists {
		return domain.RefreshSessionID{}, ErrRefreshSessionNotFound
	}
	return sid, nil
}

func (s *Service) JWKS(ctx context.Context) (_ []port.JWK, err error) {
	defer derrors.Wrap(&err, "session.Service.JWKS")
	return s.d.AccessKeys.JWKS(ctx)
}
