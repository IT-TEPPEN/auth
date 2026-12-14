// Package usecase holds the audit log use cases: reading the audit log (ADR-012 §4). It may import
// only domain, port, platform/audit and platform/derrors.
package usecase

import (
	"context"
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Event is a stored event with the users it names, for the screen. ActorUser and TargetUser are
// nil when the actor or target is not a user, or the user no longer exists.
type Event struct {
	*domain.Entry
	ActorUser  *port.User
	TargetUser *port.User
}

func checkPeriod(f domain.Filter) error {
	if f.From != nil && f.To != nil && !f.From.Before(*f.To) {
		return ErrInvalidPeriod
	}
	return nil
}

// withUsers names the users that the entries' actors and targets are.
func withUsers(ctx context.Context, directory port.UserDirectoryPort, entries []*domain.Entry) ([]Event, error) {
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
		if users, err = directory.Users(ctx, ids); err != nil {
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
