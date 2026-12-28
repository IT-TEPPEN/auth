package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	// ErrApprovalRequestNotFound: also for one that is approved, that another took the place of, or
	// that a change of the app's URL cancelled.
	ErrApprovalRequestNotFound = errors.New("承認の申し込みが見つかりません")
	ErrApprovalRequestExpired  = errors.New("承認の申し込みの期限が切れました")
	ErrApprovalRequestRejected = errors.New("承認の申し込みは、もう断られています")
	ErrKeyAlreadyApproved      = errors.New("この鍵は、もう承認されています")
	ErrNotApproved             = errors.New("アプリは承認されていません")
	// ErrDuplicateApprovalRequestID: another request has the ID (two random IDs met).
	ErrDuplicateApprovalRequestID = errors.New("同じ ID の承認の申し込みがあります")
)

// Approval is an administrator's word that the app is safe (ADR-026 §8), with the key the app proves
// itself with.
type Approval struct {
	Key        value.PublicKey
	URL        value.AppURL // as the approval was requested, as the next
	Repository value.RepositoryURL
	ApprovedBy value.AccountID
	ApprovedAt time.Time
}

// ApprovalRequest is an owner's request that an administrator approve the app with a key (ADR-026
// §8). An approved one becomes the app's Approval; a rejected one stays until the next.
type ApprovalRequest struct {
	ID          value.ApprovalRequestID
	Key         value.PublicKey
	URL         value.AppURL // where the key was taken from; zero if the owner pasted it
	Repository  value.RepositoryURL
	RequestedBy value.AccountID
	RequestedAt time.Time
	ExpiresAt   time.Time
	RejectedBy  value.AccountID // zero unless rejected
	RejectedAt  time.Time
}

func (r ApprovalRequest) Rejected() bool { return !r.RejectedBy.IsZero() }

// AwaitsDecision reports whether an administrator can decide on it.
func (r ApprovalRequest) AwaitsDecision(now time.Time) bool {
	return !r.Rejected() && now.Before(r.ExpiresAt)
}

// RequestApproval takes the place of the app's last request: an approved app has one key. The key
// must have been taken from the URL the app has now.
func (a *App) RequestApproval(request value.ApprovalRequestValues, by value.AccountID, now time.Time) error {
	switch {
	case !a.IsOwner(by):
		return ErrNotOwner
	case request.ID.IsZero():
		return value.ErrInvalidApprovalRequestID
	case request.Key.IsZero():
		return value.ErrInvalidPublicKey
	case request.URL != a.url:
		return ErrAppVersionConflict
	case a.approval != nil && a.approval.Key == request.Key:
		return ErrKeyAlreadyApproved
	}
	a.approvalRequest = &ApprovalRequest{
		ID: request.ID, Key: request.Key, URL: request.URL, Repository: request.Repository,
		RequestedBy: by, RequestedAt: now, ExpiresAt: now.Add(value.ApprovalRequestLifetime),
	}
	a.events = append(a.events, AppApprovalRequested{By: by, App: a.id, Key: request.Key, URL: request.URL, Repository: request.Repository})
	return nil
}

// Approve approves the app with the request's key. An approved app gets the new key in place of
// the old one (ADR-026 §8).
func (a *App) Approve(id value.ApprovalRequestID, by value.AccountID, now time.Time) error {
	r, err := a.toDecide(id, by, now)
	if err != nil {
		return err
	}
	approved := AppApproved{By: by, App: a.id, Key: r.Key, URL: r.URL, Repository: r.Repository}
	if a.approval != nil {
		approved.Replaced = a.approval.Key
	}
	a.approval = &Approval{Key: r.Key, URL: r.URL, Repository: r.Repository, ApprovedBy: by, ApprovedAt: now}
	a.approvalRequest = nil
	a.updatedAt = now
	a.events = append(a.events, approved)
	return nil
}

func (a *App) RejectApproval(id value.ApprovalRequestID, by value.AccountID, now time.Time) error {
	r, err := a.toDecide(id, by, now)
	if err != nil {
		return err
	}
	r.RejectedBy, r.RejectedAt = by, now
	a.events = append(a.events, AppApprovalRejected{By: by, App: a.id, Key: r.Key, URL: r.URL, Repository: r.Repository})
	return nil
}

func (a *App) toDecide(id value.ApprovalRequestID, by value.AccountID, now time.Time) (*ApprovalRequest, error) {
	r := a.approvalRequest
	switch {
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	case r == nil || r.ID != id:
		return nil, ErrApprovalRequestNotFound
	case r.Rejected():
		return nil, ErrApprovalRequestRejected
	case !r.AwaitsDecision(now):
		return nil, ErrApprovalRequestExpired
	}
	return r, nil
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

func (a *App) KeyStatus(key value.PublicKey, now time.Time) value.KeyStatus {
	r := a.approvalRequest
	switch {
	case a.approval != nil && a.approval.Key == key:
		return value.KeyApproved
	case r == nil || r.Key != key:
		return value.KeyUnknown
	case r.Rejected():
		return value.KeyRejected
	case r.AwaitsDecision(now):
		return value.KeyRequested
	}
	return value.KeyExpired
}

// MaySignIn: the app may sign the person in with the scopes now, because an administrator approved
// it or consent, the person's, covers them all (ADR-026 §3, §5). offline_access needs both: only an
// approved app asks for it, and the person sees it on the consent screen (ADR-027 §6). A stopped app
// signs nobody in (ADR-026 §4).
func (a *App) MaySignIn(consent *Consent, scopes []value.ScopeName, now time.Time) bool {
	if a.IsStopped() {
		return false
	}
	others := slices.DeleteFunc(slices.Clone(scopes), func(s value.ScopeName) bool { return s == value.OfflineAccess })
	if len(others) < len(scopes) && !(a.MayUseOfflineAccess() && consent.Covers([]value.ScopeName{value.OfflineAccess}, now)) {
		return false
	}
	return a.approval != nil || consent.Covers(others, now)
}

// MayUseOfflineAccess: only an app an administrator approved may ask for offline_access (ADR-027 §6).
func (a *App) MayUseOfflineAccess() bool { return a.approval != nil }

// Approval is nil if the app is not approved.
func (a *App) Approval() *Approval {
	if a.approval == nil {
		return nil
	}
	approval := *a.approval
	return &approval
}

// ApprovalRequest is the last request unless it was approved, nil if there is none.
func (a *App) ApprovalRequest() *ApprovalRequest {
	if a.approvalRequest == nil {
		return nil
	}
	request := *a.approvalRequest
	return &request
}
