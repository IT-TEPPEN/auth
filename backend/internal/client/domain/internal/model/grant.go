package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrGrantNotFound = errors.New("許可が見つかりません")
	// ErrDuplicateGrantID: another grant has the ID (the random IDs of two grants met).
	ErrDuplicateGrantID = errors.New("同じ ID の許可があります")
	// ErrDuplicateGrant: the app already has a grant of the scope for the mode (two requests met).
	ErrDuplicateGrant = errors.New("同じスコープと使い方の申し込みがあります")
	ErrNoSuchScope    = errors.New("API にそのスコープはありません")
	// ErrOwnAPI: an app's own API is not something it asks itself for.
	ErrOwnAPI = errors.New("自分のアプリの API は申し込めません")
	// ErrNotRequested: only a request is refused; an approved grant is revoked instead.
	ErrNotRequested = errors.New("申し込み中ではありません")
	// ErrScopeInUse: a scope with grants or requests stays until they are revoked.
	ErrScopeInUse = errors.New("許可か申し込みのあるスコープは消せません")
)

// Grant is the promise that an app may use one scope of another app's API, in one mode (ADR-026
// §4). The app's owners ask for it; the owners of the API's app decide (administrators for the
// auth app's own API). Each grant is its own aggregate; that an app has one grant per scope and
// mode, and that the scope exists while it has grants, span aggregates and are kept by the
// repository.
//
//   - A scope that needs no approval is approved on request, by nobody (ADR-026 §3).
//   - A rejected grant can be asked for again.
//   - Revoking ends the grant; it is removed, and the audit log keeps it.
type Grant struct {
	id          value.GrantID
	app         value.AppID
	api         value.APIID
	scope       value.ScopeName
	mode        value.GrantMode
	status      value.GrantStatus
	requestedBy value.AccountID
	requestedAt time.Time
	decidedBy   value.AccountID // zero while requested, and when approved on request
	decidedAt   time.Time       // zero while requested
	revoked     bool
	events      []Event
}

// NewGrant is app's request for a scope of api.
func NewGrant(id value.GrantID, app value.AppID, api *API, request value.GrantRequest, by value.AccountID, now time.Time) (*Grant, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidGrantID
	case app.IsZero():
		return nil, value.ErrInvalidAppID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	case api.App() == app:
		return nil, ErrOwnAPI
	}
	scope, ok := api.Scope(request.Scope)
	if !ok {
		return nil, ErrNoSuchScope
	}
	g := &Grant{
		id: id, app: app, api: api.ID(), scope: request.Scope, mode: request.Mode,
		status: value.Requested, requestedBy: by, requestedAt: now,
	}
	g.events = []Event{GrantRequested{By: by, Grant: g.facts()}}
	g.approveOnRequest(scope, now)
	return g, nil
}

func (g *Grant) approveOnRequest(scope value.Scope, now time.Time) {
	if scope.GrantPolicy() != value.OnRequest {
		return
	}
	g.status, g.decidedBy, g.decidedAt = value.Approved, value.AccountID{}, now
	g.events = append(g.events, GrantApprovedOnRequest{Grant: g.facts()})
}

type GrantSnapshot struct {
	ID          value.GrantID
	App         value.AppID
	API         value.APIID
	Scope       value.ScopeName
	Mode        value.GrantMode
	Status      value.GrantStatus
	RequestedBy value.AccountID
	RequestedAt time.Time
	DecidedBy   value.AccountID
	DecidedAt   time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGrant(s GrantSnapshot) *Grant {
	return &Grant{
		id: s.ID, app: s.App, api: s.API, scope: s.Scope, mode: s.Mode, status: s.Status,
		requestedBy: s.RequestedBy, requestedAt: s.RequestedAt, decidedBy: s.DecidedBy, decidedAt: s.DecidedAt,
	}
}

// RequestAgain asks again for a rejected grant of a scope of api. A grant requested or approved stays
// as it is.
func (g *Grant) RequestAgain(api *API, by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case api.ID() != g.api:
		return ErrNoSuchScope
	case g.status != value.Rejected:
		return nil
	}
	scope, ok := api.Scope(g.scope)
	if !ok { // the scopes' foreign key keeps the scope while it has grants
		return ErrNoSuchScope
	}
	g.status, g.requestedBy, g.requestedAt = value.Requested, by, now
	g.decidedBy, g.decidedAt = value.AccountID{}, time.Time{}
	g.events = append(g.events, GrantRequested{By: by, Grant: g.facts()})
	g.approveOnRequest(scope, now)
	return nil
}

// Approve grants a request, or one rejected before. An approved grant stays as it is.
func (g *Grant) Approve(by value.AccountID, now time.Time) error {
	if by.IsZero() {
		return value.ErrInvalidAccountID
	}
	if g.status == value.Approved {
		return nil
	}
	g.status, g.decidedBy, g.decidedAt = value.Approved, by, now
	g.events = append(g.events, GrantApproved{By: by, Grant: g.facts()})
	return nil
}

// Reject refuses a request. A rejected grant stays as it is.
func (g *Grant) Reject(by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case g.status == value.Rejected:
		return nil
	case g.status != value.Requested:
		return ErrNotRequested
	}
	g.status, g.decidedBy, g.decidedAt = value.Rejected, by, now
	g.events = append(g.events, GrantRejected{By: by, Grant: g.facts()})
	return nil
}

// Revoke ends the grant, whatever its status: the API's side takes it back, or the app gives it up.
func (g *Grant) Revoke(by value.AccountID) error {
	if by.IsZero() {
		return value.ErrInvalidAccountID
	}
	g.revoked = true
	g.events = append(g.events, GrantRevoked{By: by, Grant: g.facts(), Status: g.status})
	return nil
}

func (g *Grant) facts() GrantFacts {
	return GrantFacts{ID: g.id, App: g.app, API: g.api, Scope: g.scope, Mode: g.mode}
}

func (g *Grant) ID() value.GrantID { return g.id }

// App is the app that uses the scope.
func (g *Grant) App() value.AppID { return g.app }

func (g *Grant) API() value.APIID { return g.api }

func (g *Grant) Scope() value.ScopeName { return g.scope }

func (g *Grant) Mode() value.GrantMode { return g.mode }

func (g *Grant) Status() value.GrantStatus { return g.status }

func (g *Grant) RequestedBy() value.AccountID { return g.requestedBy }

func (g *Grant) RequestedAt() time.Time { return g.requestedAt }

// DecidedBy is zero while the grant is requested.
func (g *Grant) DecidedBy() value.AccountID { return g.decidedBy }

// DecidedAt is zero while the grant is requested.
func (g *Grant) DecidedAt() time.Time { return g.decidedAt }

// Revoked grants are removed by the repository.
func (g *Grant) Revoked() bool { return g.revoked }

// Events are the changes made since the grant was created or restored.
func (g *Grant) Events() []Event { return slices.Clone(g.events) }
