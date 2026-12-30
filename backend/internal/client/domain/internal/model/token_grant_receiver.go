package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var ErrNoAuthorizationDetailsType = errors.New("authorization_details の type の名前がありません")

// TokenGrantReceiver is an administrator's word that the API may receive token grants (ADR-010 §1.3):
// it can then take out the secrets of whoever grants it one.
type TokenGrantReceiver struct {
	Types      []value.AuthorizationDetailsType // at least one, without duplicates
	ApprovedBy value.AccountID
	ApprovedAt time.Time
}

// ApproveTokenGrantReceiver also replaces the types of an API approved before. It does nothing when
// they are the same. The version stays: it guards what the owners edit.
func (a *API) ApproveTokenGrantReceiver(types []value.AuthorizationDetailsType, by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.IsSelf():
		return ErrSelfAPIImmutable
	case len(types) == 0:
		return ErrNoAuthorizationDetailsType
	case a.tokenGrantReceiver != nil && slices.Equal(a.tokenGrantReceiver.Types, types):
		return nil
	}
	a.tokenGrantReceiver = &TokenGrantReceiver{Types: slices.Clone(types), ApprovedBy: by, ApprovedAt: now}
	a.updatedAt = now
	a.events = append(a.events, TokenGrantReceiverApproved{By: by, API: a.id, Types: slices.Clone(types)})
	return nil
}

// WithdrawTokenGrantReceiver does nothing to an API not approved.
func (a *API) WithdrawTokenGrantReceiver(by value.AccountID, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.tokenGrantReceiver == nil:
		return nil
	}
	a.tokenGrantReceiver = nil
	a.updatedAt = now
	a.events = append(a.events, TokenGrantReceiverWithdrawn{By: by, API: a.id})
	return nil
}

// TokenGrantReceiver is nil unless an administrator approved the API as one.
func (a *API) TokenGrantReceiver() *TokenGrantReceiver { return cloneReceiver(a.tokenGrantReceiver) }

func cloneReceiver(r *TokenGrantReceiver) *TokenGrantReceiver {
	if r == nil {
		return nil
	}
	return &TokenGrantReceiver{Types: slices.Clone(r.Types), ApprovedBy: r.ApprovedBy, ApprovedAt: r.ApprovedAt}
}
