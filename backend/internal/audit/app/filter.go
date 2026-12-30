package app

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/audit/domain"
)

// FilterInput selects audit events as they are asked for. Empty fields match everything.
type FilterInput struct {
	// From is inclusive and To exclusive.
	From, To  *time.Time
	ActorType string
	ActorID   string
	// Action is one action ("users:create"), or every action of a resource when it ends with ":" ("users:").
	Action     string
	TargetType string
	TargetID   string
	Result     string
	AppID      string
	// BeforeID pages back from the newest: only events with a smaller ID. 0 starts at the newest.
	BeforeID int64
}

func filterOf(in FilterInput) (domain.Filter, error) {
	f := domain.Filter{
		From: in.From, To: in.To, ActorID: in.ActorID, Action: in.Action,
		TargetType: in.TargetType, TargetID: in.TargetID, App: in.AppID, BeforeID: in.BeforeID,
	}
	if in.ActorType != "" {
		t, err := domain.ParseActorType(in.ActorType)
		if err != nil {
			return domain.Filter{}, err
		}
		f.ActorType = &t
	}
	if in.Result != "" {
		r, err := domain.ParseResult(in.Result)
		if err != nil {
			return domain.Filter{}, err
		}
		f.Result = &r
	}
	return f, nil
}
