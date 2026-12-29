package teppenauth

import (
	"context"
	"errors"
	"net/url"
	"slices"
)

// keyStatus is what the auth app says about a key (its ADR-026 §8).
type keyStatus string

const (
	keyApproved  keyStatus = "approved"
	keyRequested keyStatus = "requested"
	keyRejected  keyStatus = "rejected"
	keyExpired   keyStatus = "expired"
	keyUnknown   keyStatus = "unknown" // not requested, or no longer approved
)

// approval is that of the app by an administrator of the auth app (its ADR-026 §8), as it is now.
type approval struct {
	keys                       appKeys
	approvedStatus, nextStatus keyStatus
}

// newlyApproved is the next key, if it is approved and so takes the place of the approved one, or else nil.
func (a approval) newlyApproved() *appKey {
	if a.nextStatus == keyApproved {
		return a.keys.next
	}
	return nil
}

// usable is the key the app can use now, or nil.
func (a approval) usable() *appKey {
	if key := a.newlyApproved(); key != nil {
		return key
	}
	if a.approvedStatus == keyApproved {
		return a.keys.approved
	}
	return nil
}

// approval asks the auth app.
func (a *registeredApp) approval(ctx context.Context) (approval, error) {
	keys, err := a.keys.find(ctx)
	if err != nil {
		return approval{}, err
	}
	approvedStatus, err := a.statusOf(ctx, keys.approved)
	if err != nil {
		return approval{}, err
	}
	nextStatus, err := a.statusOf(ctx, keys.next)
	return approval{keys: keys, approvedStatus: approvedStatus, nextStatus: nextStatus}, err
}

func (a *registeredApp) statusOf(ctx context.Context, key *appKey) (keyStatus, error) {
	if key == nil {
		return keyUnknown, nil
	}
	assertion, err := key.assertion(a.appID, a.appID, a.oauth2.issuerURL)
	if err != nil {
		return "", err
	}
	var answer struct {
		Status keyStatus `json:"status"`
	}
	err = a.oauth2.post(ctx, "/oauth2/key-status", "", url.Values{
		"client_id":             {a.appID},
		"client_assertion_type": {clientAssertionType},
		"client_assertion":      {assertion},
	}, &answer)
	if err != nil {
		return "", err
	}
	known := []keyStatus{keyApproved, keyRequested, keyRejected, keyExpired, keyUnknown}
	if !slices.Contains(known, answer.Status) {
		return "", &AuthAppError{cause: errors.New("no key status")}
	}
	return answer.Status, nil
}
