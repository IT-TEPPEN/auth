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
//   - A scope's grant policy may approve a request as it is made, by nobody (ADR-026 §4). A grant
//     approved because the app is approved works only while the app stays approved, so that taking
//     the app's approval away needs no change to its grants.
//   - A rejected grant, or one still requested, can be asked for again.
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
	decidedBy   value.AccountID // zero while requested, and when approved by the policy
	decidedAt   time.Time       // zero while requested
	// approvedBy is the policy that approved the grant without anyone; zero otherwise.
	approvedBy value.GrantPolicy
	revoked    bool
	events     []Event
}

// NewGrant is app's request for a scope of api.
func NewGrant(id value.GrantID, app *App, api *API, request value.GrantRequest, by value.AccountID, now time.Time) (*Grant, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidGrantID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	case api.App() == app.ID():
		return nil, ErrOwnAPI
	}
	scope, ok := api.Scope(request.Scope)
	if !ok {
		return nil, ErrNoSuchScope
	}
	g := &Grant{
		id: id, app: app.ID(), api: api.ID(), scope: request.Scope, mode: request.Mode,
		status: value.Requested, requestedBy: by, requestedAt: now,
	}
	g.events = []Event{GrantRequested{By: by, Grant: g.facts()}}
	g.approveByPolicy(scope, app, now)
	return g, nil
}

// approveByPolicy approves the request as it is made if the scope's policy lets app have it so.
func (g *Grant) approveByPolicy(scope value.Scope, app *App, now time.Time) {
	if !approvesByPolicy(scope, app) {
		return
	}
	g.status, g.decidedBy, g.decidedAt, g.approvedBy = value.Approved, value.AccountID{}, now, scope.GrantPolicy()
	g.events = append(g.events, GrantApprovedByPolicy{Grant: g.facts(), Policy: scope.GrantPolicy()})
}

func approvesByPolicy(scope value.Scope, app *App) bool {
	policy := scope.GrantPolicy()
	return policy == value.OnRequest || policy == value.OnRequestByApprovedApp && app.Approval() != nil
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
	ApprovedBy  value.GrantPolicy
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGrant(s GrantSnapshot) *Grant {
	return &Grant{
		id: s.ID, app: s.App, api: s.API, scope: s.Scope, mode: s.Mode, status: s.Status,
		requestedBy: s.RequestedBy, requestedAt: s.RequestedAt, decidedBy: s.DecidedBy, decidedAt: s.DecidedAt,
		approvedBy: s.ApprovedBy,
	}
}

// RequestAgain asks again, for app, for a grant of a scope of api. A rejected grant is requested
// anew; a grant still requested is approved if the scope's policy now lets app have it so, as when
// the app was approved since. An approved grant stays as it is.
func (g *Grant) RequestAgain(app *App, api *API, by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case app.ID() != g.app || api.ID() != g.api:
		return ErrNoSuchScope
	case g.status == value.Approved:
		return nil
	}
	scope, ok := api.Scope(g.scope)
	if !ok { // the scopes' foreign key keeps the scope while it has grants
		return ErrNoSuchScope
	}
	if g.status == value.Requested && !approvesByPolicy(scope, app) {
		return nil
	}
	g.status, g.requestedBy, g.requestedAt = value.Requested, by, now
	g.decidedBy, g.decidedAt = value.AccountID{}, time.Time{}
	g.events = append(g.events, GrantRequested{By: by, Grant: g.facts()})
	g.approveByPolicy(scope, app, now)
	return nil
}

// Approve grants a request, or one rejected before. A grant approved because the app is approved
// becomes approved by by, so that it no longer depends on the app's approval; any other approved
// grant stays as it is.
func (g *Grant) Approve(by value.AccountID, now time.Time) error {
	if by.IsZero() {
		return value.ErrInvalidAccountID
	}
	if g.status == value.Approved && g.approvedBy != value.OnRequestByApprovedApp {
		return nil
	}
	g.status, g.decidedBy, g.decidedAt, g.approvedBy = value.Approved, by, now, value.GrantPolicy{}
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

// ApprovedBy is the policy that approved the grant without anyone; zero otherwise.
func (g *Grant) ApprovedBy() value.GrantPolicy { return g.approvedBy }

// InEffect tells whether app, the grant's app, may use the scope now: the grant is approved, and if
// it was approved because the app is approved, the app still is (ADR-026 §8).
func (g *Grant) InEffect(app *App) bool {
	if g.status != value.Approved || app.ID() != g.app {
		return false
	}
	return g.approvedBy != value.OnRequestByApprovedApp || app.Approval() != nil
}

// Revoked grants are removed by the repository.
func (g *Grant) Revoked() bool { return g.revoked }

// Events are the changes made since the grant was created or restored.
func (g *Grant) Events() []Event { return slices.Clone(g.events) }
