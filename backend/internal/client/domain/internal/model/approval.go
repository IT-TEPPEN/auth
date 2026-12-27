package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrRegistrationNotFound = errors.New("承認の申し込みが見つかりません")
	// ErrTooManyRegistrations: at most MaxWaitingRegistrations of an app wait for an owner at a time,
	// since anyone may start one without signing in.
	ErrTooManyRegistrations = errors.New("承認の申し込みが多すぎます")
	ErrRegistrationExpired  = errors.New("承認の申し込みの期限が切れました")
	// ErrRegistrationNotRequested: an administrator decides only on what an owner requested.
	ErrRegistrationNotRequested = errors.New("持ち主が、まだ承認を申し込んでいません")
	ErrRegistrationRequested    = errors.New("承認は、もう申し込まれています")
	// ErrRegistrationDecided: a request is approved or rejected once.
	ErrRegistrationDecided = errors.New("承認の申し込みは、もう決まっています")
	ErrNotApproved         = errors.New("アプリは承認されていません")
	// ErrSlowDown: the app asked for the answer sooner than value.RegistrationInterval (RFC 8628 §3.5).
	ErrSlowDown = errors.New("問い合わせの間隔が短すぎます")
	// ErrDuplicateUserCode: another request has the code (two random codes met).
	ErrDuplicateUserCode = errors.New("同じ確認コードの申し込みがあります")
)

const MaxWaitingRegistrations = 5

// Approval is an administrator's word that the app is safe (ADR-026 §8), with the key the app proves
// itself with.
type Approval struct {
	Key        value.PublicKey
	Repository value.RepositoryURL // as the owner requested the approval
	ApprovedBy value.AccountID
	ApprovedAt time.Time
}

// Registration is a new key an app wants to be approved with (ADR-026 §8). The app starts it without
// anyone signing in, an owner requests the approval with it, and an administrator decides. The app
// asks for the answer with its device_code.
type Registration struct {
	UserCode    value.UserCode
	DeviceCode  value.DeviceCodeHash
	Key         value.PublicKey
	From        string
	Status      value.RegistrationStatus
	StartedAt   time.Time
	ExpiresAt   time.Time           // of the wait for the owner, then of the wait for the administrator
	PolledAt    time.Time           // zero until the app asks for the answer
	Repository  value.RepositoryURL // zero until requested, as the next two
	RequestedBy value.AccountID
	RequestedAt time.Time
	DecidedBy   value.AccountID // zero until decided
	DecidedAt   time.Time       // zero until decided
}

func (r Registration) expired(now time.Time) bool { return !now.Before(r.ExpiresAt) }

// AwaitsDecision reports whether an administrator can decide on it.
func (r Registration) AwaitsDecision(now time.Time) bool {
	return r.Status == value.RegistrationRequested && !r.expired(now)
}

// Register starts a registration. Expired ones go.
func (a *App) Register(request value.RegistrationRequest, now time.Time) error {
	switch {
	case request.UserCode.IsZero():
		return value.ErrInvalidUserCode
	case request.Key.IsZero():
		return value.ErrInvalidPublicKey
	}
	a.registrations = slices.DeleteFunc(a.registrations, func(r Registration) bool { return r.expired(now) })
	waiting := 0
	for _, r := range a.registrations {
		if r.Status == value.RegistrationStarted {
			waiting++
		}
	}
	if waiting >= MaxWaitingRegistrations {
		return ErrTooManyRegistrations
	}
	a.registrations = append(a.registrations, Registration{
		UserCode: request.UserCode, DeviceCode: request.DeviceCode, Key: request.Key, From: request.From,
		Status: value.RegistrationStarted, StartedAt: now, ExpiresAt: now.Add(value.RegistrationLifetime),
	})
	return nil
}

// RequestApproval: an owner says that the registration is their app's, and where its source code is.
// It takes the place of a request still waiting: an approved app has one key.
func (a *App) RequestApproval(code value.UserCode, repository value.RepositoryURL, by value.AccountID, now time.Time) error {
	i := slices.IndexFunc(a.registrations, func(r Registration) bool { return r.UserCode == code })
	switch {
	case !a.IsOwner(by):
		return ErrNotOwner
	case i < 0:
		return ErrRegistrationNotFound
	case a.registrations[i].Status == value.RegistrationApproved, a.registrations[i].Status == value.RegistrationRejected:
		return ErrRegistrationDecided
	case a.registrations[i].expired(now):
		return ErrRegistrationExpired
	case a.registrations[i].Status == value.RegistrationRequested:
		return ErrRegistrationRequested
	}
	r := &a.registrations[i]
	r.Status, r.Repository, r.RequestedBy, r.RequestedAt = value.RegistrationRequested, repository, by, now
	r.ExpiresAt = now.Add(value.ApprovalRequestLifetime)
	a.events = append(a.events, AppApprovalRequested{By: by, App: a.id, Key: r.Key, From: r.From, Repository: repository})
	a.registrations = slices.DeleteFunc(a.registrations, func(other Registration) bool {
		return other.Status == value.RegistrationRequested && other.UserCode != code
	})
	return nil
}

// Approve approves the app with the request's key. An approved app gets the new key in place of
// the old one (ADR-026 §8).
func (a *App) Approve(code value.UserCode, by value.AccountID, now time.Time) error {
	r, err := a.decide(code, by, now, value.RegistrationApproved)
	if err != nil {
		return err
	}
	approved := AppApproved{By: by, App: a.id, Key: r.Key, From: r.From, Repository: r.Repository}
	if a.approval != nil {
		approved.Replaced = a.approval.Key
	}
	a.approval = &Approval{Key: r.Key, Repository: r.Repository, ApprovedBy: by, ApprovedAt: now}
	a.updatedAt = now
	a.events = append(a.events, approved)
	return nil
}

func (a *App) RejectRegistration(code value.UserCode, by value.AccountID, now time.Time) error {
	r, err := a.decide(code, by, now, value.RegistrationRejected)
	if err != nil {
		return err
	}
	a.events = append(a.events, AppRegistrationRejected{By: by, App: a.id, Key: r.Key, From: r.From})
	return nil
}

func (a *App) decide(code value.UserCode, by value.AccountID, now time.Time, status value.RegistrationStatus) (Registration, error) {
	if by.IsZero() {
		return Registration{}, value.ErrInvalidAccountID
	}
	i := slices.IndexFunc(a.registrations, func(r Registration) bool { return r.UserCode == code })
	switch {
	case i < 0:
		return Registration{}, ErrRegistrationNotFound
	case a.registrations[i].Status == value.RegistrationApproved, a.registrations[i].Status == value.RegistrationRejected:
		return Registration{}, ErrRegistrationDecided
	case a.registrations[i].expired(now):
		return Registration{}, ErrRegistrationExpired
	case a.registrations[i].Status == value.RegistrationStarted:
		return Registration{}, ErrRegistrationNotRequested
	}
	r := &a.registrations[i]
	r.Status, r.DecidedBy, r.DecidedAt = status, by, now
	return *r, nil
}

// WithdrawApproval takes the approval away with its key; approving again takes a new request
// (ADR-026 §8).
func (a *App) WithdrawApproval(by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.approval == nil:
		return ErrNotApproved
	}
	a.events = append(a.events, AppApprovalWithdrawn{By: by, App: a.id, Key: a.approval.Key})
	a.approval = nil
	a.updatedAt = now
	return nil
}

// Poll answers the app asking how its request stands, and remembers when it asked. The caller has
// checked that the app signed the question with the request's key.
func (a *App) Poll(deviceCode value.DeviceCodeHash, now time.Time) (value.RegistrationStatus, error) {
	i := slices.IndexFunc(a.registrations, func(r Registration) bool { return r.DeviceCode == deviceCode })
	if i < 0 {
		return value.RegistrationStatus{}, ErrRegistrationNotFound
	}
	r := &a.registrations[i]
	polledAt := r.PolledAt
	r.PolledAt = now
	switch {
	case (r.Status == value.RegistrationStarted || r.Status == value.RegistrationRequested) && r.expired(now):
		return value.RegistrationStatus{}, ErrRegistrationExpired
	case !polledAt.IsZero() && now.Sub(polledAt) < value.RegistrationInterval:
		return value.RegistrationStatus{}, ErrSlowDown
	}
	return r.Status, nil
}

// Approval is nil if the app is not approved.
func (a *App) Approval() *Approval {
	if a.approval == nil {
		return nil
	}
	approval := *a.approval
	return &approval
}

// Registrations are those kept, expired ones included until the app starts another.
func (a *App) Registrations() []Registration { return slices.Clone(a.registrations) }

// RegistrationOf returns the registration with the user code.
func (a *App) RegistrationOf(code value.UserCode) (Registration, bool) {
	i := slices.IndexFunc(a.registrations, func(r Registration) bool { return r.UserCode == code })
	if i < 0 {
		return Registration{}, false
	}
	return a.registrations[i], true
}

// RegistrationByDeviceCode returns the registration the app asks about.
func (a *App) RegistrationByDeviceCode(deviceCode value.DeviceCodeHash) (Registration, bool) {
	i := slices.IndexFunc(a.registrations, func(r Registration) bool { return r.DeviceCode == deviceCode })
	if i < 0 {
		return Registration{}, false
	}
	return a.registrations[i], true
}
