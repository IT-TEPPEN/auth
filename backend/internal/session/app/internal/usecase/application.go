package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueForApplication issues tokens that another application (audience) accepts. The refresh session is a
// short handoff: the application is expected to refresh it right away.
func (s *Service) IssueForApplication(ctx context.Context, accountID int64, audience string) (_ *Tokens, err error) {
	defer derrors.Wrap(&err, "session.Service.IssueForApplication")
	aud, err := domain.NewApplicationAudience(audience)
	if err != nil {
		return nil, err
	}
	if !s.d.Applications.Allows(aud) {
		return nil, domain.ErrInvalidApplicationAudience
	}
	id, err := domain.NewAccountID(accountID)
	if err != nil {
		return nil, err
	}
	subject, err := s.d.Subjects.Subject(ctx, id)
	if err != nil {
		return nil, err
	}
	if subject == nil || !subject.Initialized() {
		return nil, ErrNotInitialized
	}
	return s.issueFor(ctx, id, aud, func(sid domain.RefreshSessionID) (domain.RefreshSession, error) {
		return domain.NewHandoffSession(sid, s.d.Now())
	})
}

// RefreshForApplication issues new tokens for the audience from one of its refresh tokens.
// As in the Python version, the used session stays and a new one with the full lifetime is added.
func (s *Service) RefreshForApplication(ctx context.Context, raw, audience string) (_ *Tokens, err error) {
	defer derrors.Wrap(&err, "session.Service.RefreshForApplication")
	aud, err := domain.NewAudience(audience)
	if err != nil {
		return nil, ErrRefreshSessionNotFound
	}
	sid, err := s.validSession(ctx, raw, aud)
	if err != nil {
		return nil, err
	}
	return s.issueFor(ctx, sid.AccountID(), aud, func(next domain.RefreshSessionID) (domain.RefreshSession, error) {
		return domain.NewRefreshSession(next, s.d.Now().Add(s.d.RefreshTokens.Lifetime()))
	})
}

// SessionView is a refresh session with its owner, for the session lists.
type SessionView struct {
	port.SessionRow
	Owner *domain.Subject // nil if the account no longer exists
}

// Sessions lists the sessions of other applications: the actor's own, or everyone's (admins only).
func (s *Service) Sessions(ctx context.Context, actor principal.Principal, everyone bool) (_ []SessionView, err error) {
	defer derrors.Wrap(&err, "session.Service.Sessions")
	var account *domain.AccountID
	if everyone {
		if !actor.IsAdmin() {
			return nil, audit.Deny(ErrNotAllowedListAll, actionListAll, nil)
		}
	} else {
		id, err := domain.NewAccountID(actor.AccountID())
		if err != nil {
			return []SessionView{}, nil
		}
		account = &id
	}
	rows, err := s.d.Listings.ApplicationSessions(ctx, account)
	if err != nil {
		return nil, err
	}
	owners := map[domain.AccountID]*domain.Subject{}
	views := make([]SessionView, 0, len(rows))
	for _, r := range rows {
		owner, ok := owners[r.AccountID]
		if !ok {
			if owner, err = s.d.Subjects.Subject(ctx, r.AccountID); err != nil {
				return nil, err
			}
			owners[r.AccountID] = owner
		}
		views = append(views, SessionView{SessionRow: r, Owner: owner})
	}
	return views, nil
}

// RemoveMySession deletes the actor's sessions with the key. A key of someone else's session deletes nothing.
func (s *Service) RemoveMySession(ctx context.Context, actor principal.Principal, key string) (err error) {
	defer derrors.Wrap(&err, "session.Service.RemoveMySession")
	id, err := domain.NewAccountID(actor.AccountID())
	if err != nil {
		return nil
	}
	k, err := domain.NewSessionKey(key)
	if err != nil {
		return nil
	}
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		n, err := s.d.Sessions.DeleteByKey(ctx, id, k)
		if err != nil || n == 0 {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.UserActor(id.Int64()), Action: actionDeleteSession,
			Target: sessionTarget(k), Result: audit.Success,
		})
	})
}
