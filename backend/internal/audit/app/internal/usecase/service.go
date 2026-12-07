// Package usecase holds the audit log use cases: reading the audit log (ADR-012 §4). It may import
// only domain, port, platform/audit and platform/derrors.
package usecase

import (
	"context"
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Deps struct {
	Events domain.Repository
	Audit  port.AuditLog
	Users  port.UserDirectory
}

type Service struct{ d Deps }

func NewService(d Deps) *Service { return &Service{d: d} }

// Actor is the signed-in user, taken from the access token.
type Actor struct {
	AccountID int64
	IsAdmin   bool
}

const (
	// PageSize is the number of events per page of the list.
	PageSize = 100
	// ExportLimit caps one CSV file; a wider period has to be split.
	ExportLimit = 10000
)

// Event is a stored event with the users it names, for the screen. ActorUser and TargetUser are
// nil when the actor or target is not a user, or the user no longer exists.
type Event struct {
	*domain.Entry
	ActorUser  *port.User
	TargetUser *port.User
}

type Page struct {
	Events []Event
	// NextBeforeID is the BeforeID of the next (older) page, or 0 if this is the last one.
	NextBeforeID int64
}

// List returns a page of events, newest first. Only admins may read the audit log.
func (s *Service) List(ctx context.Context, actor Actor, f domain.Filter) (_ Page, err error) {
	defer derrors.Wrap(&err, "audit.Service.List")
	if !actor.IsAdmin {
		return Page{}, audit.Deny(ErrNotAllowedList, actionList, nil)
	}
	if err := check(f); err != nil {
		return Page{}, err
	}
	entries, err := s.d.Events.Find(ctx, f, PageSize+1)
	if err != nil {
		return Page{}, err
	}
	var page Page
	if len(entries) > PageSize {
		entries = entries[:PageSize]
		page.NextBeforeID = entries[PageSize-1].ID
	}
	page.Events, err = s.withUsers(ctx, entries)
	return page, err
}

// Export returns every event the filter selects, newest first, for a CSV file. Exporting is
// recorded, with the filter and the number of events.
func (s *Service) Export(ctx context.Context, actor Actor, f domain.Filter) (_ []Event, err error) {
	defer derrors.Wrap(&err, "audit.Service.Export")
	if !actor.IsAdmin {
		return nil, audit.Deny(ErrNotAllowedExport, actionExport, nil)
	}
	if err := check(f); err != nil {
		return nil, err
	}
	entries, err := s.d.Events.Find(ctx, f, ExportLimit+1)
	if err != nil {
		return nil, err
	}
	if len(entries) > ExportLimit {
		return nil, ErrTooManyToExport
	}
	events, err := s.withUsers(ctx, entries)
	if err != nil {
		return nil, err
	}
	details := filterDetails(f)
	details["count"] = len(events)
	err = s.d.Audit.Record(ctx, audit.Event{
		Actor: audit.UserActor(actor.AccountID), Action: actionExport, Result: audit.Success, Details: details,
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

func check(f domain.Filter) error {
	if f.From != nil && f.To != nil && !f.From.Before(*f.To) {
		return ErrInvalidPeriod
	}
	return nil
}

// filterDetails keeps the conditions that were given.
func filterDetails(f domain.Filter) map[string]any {
	d := map[string]any{}
	if f.From != nil {
		d["from"] = *f.From
	}
	if f.To != nil {
		d["to"] = *f.To
	}
	for k, v := range map[string]string{
		"actor_type": f.ActorType, "actor_id": f.ActorID, "action": f.Action,
		"target_type": f.TargetType, "target_id": f.TargetID, "result": f.Result,
	} {
		if v != "" {
			d[k] = v
		}
	}
	return d
}

func (s *Service) withUsers(ctx context.Context, entries []*domain.Entry) ([]Event, error) {
	var ids []int64
	for _, e := range entries {
		if id, ok := userID(e.ActorType == string(audit.User), e.ActorID); ok {
			ids = append(ids, id)
		}
		if id, ok := userID(e.TargetType == "users", e.TargetID); ok {
			ids = append(ids, id)
		}
	}
	users := map[int64]port.User{}
	if len(ids) > 0 {
		var err error
		if users, err = s.d.Users.Users(ctx, ids); err != nil {
			return nil, err
		}
	}
	lookup := func(isUser bool, raw string) *port.User {
		id, ok := userID(isUser, raw)
		if !ok {
			return nil
		}
		if u, ok := users[id]; ok {
			return &u
		}
		return nil
	}
	events := make([]Event, len(entries))
	for i, e := range entries {
		events[i] = Event{
			Entry:      e,
			ActorUser:  lookup(e.ActorType == string(audit.User), e.ActorID),
			TargetUser: lookup(e.TargetType == "users", e.TargetID),
		}
	}
	return events, nil
}

func userID(isUser bool, raw string) (int64, bool) {
	if !isUser {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil
}
