package value

import (
	"errors"
	"strings"
)

var ErrInvalidGrantID = errors.New("許可の ID が正しくありません")

// GrantIDPrefix and GrantIDRandomLength give IDs of "grant-" and 8 letters or digits.
const (
	GrantIDPrefix       = "grant-"
	GrantIDRandomLength = 8
	grantIDMaxLength    = 64
)

// GrantID is "grant-" followed by letters or digits. IDs are issued by the repository.
type GrantID struct{ value string }

func NewGrantID(s string) (GrantID, error) {
	rest, ok := strings.CutPrefix(s, GrantIDPrefix)
	if !ok || rest == "" || len(s) > grantIDMaxLength || !alphanumeric(rest) {
		return GrantID{}, ErrInvalidGrantID
	}
	return GrantID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGrantID(s string) GrantID { return GrantID{value: s} }

func (id GrantID) String() string { return id.value }

func (id GrantID) IsZero() bool { return id.value == "" }

// GrantMode is how the app uses the scope (ADR-026 §4): on behalf of a person, or as its system
// users. The two are granted apart.
type GrantMode struct{ value string }

var (
	Delegated  = GrantMode{"delegated"}
	SystemUser = GrantMode{"system_user"}
)

func NewGrantMode(s string) (GrantMode, error) {
	switch s {
	case Delegated.value:
		return Delegated, nil
	case SystemUser.value:
		return SystemUser, nil
	}
	return GrantMode{}, &Violation{Kind: KindInvalidFormat}
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGrantMode(s string) GrantMode { return GrantMode{value: s} }

func (m GrantMode) String() string { return m.value }

// GrantPolicy is how an app gets a scope (ADR-026 §4): after someone approves the request, as it
// asks, or as it asks once an administrator approved the app.
type GrantPolicy struct{ value string }

var (
	AfterApproval          = GrantPolicy{"after_approval"}
	OnRequest              = GrantPolicy{"on_request"}
	OnRequestByApprovedApp = GrantPolicy{"on_request_by_approved_app"}
)

// NewGrantPolicy takes an absent policy as AfterApproval, the safe one.
func NewGrantPolicy(s string) (GrantPolicy, error) {
	switch s {
	case "", AfterApproval.value:
		return AfterApproval, nil
	case OnRequest.value:
		return OnRequest, nil
	case OnRequestByApprovedApp.value:
		return OnRequestByApprovedApp, nil
	}
	return GrantPolicy{}, &Violation{Kind: KindInvalidFormat}
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGrantPolicy(s string) GrantPolicy { return GrantPolicy{s} }

func (p GrantPolicy) String() string { return p.value }

func (p GrantPolicy) IsZero() bool { return p.value == "" }

// GrantStatus is where a grant stands. A revoked grant is gone, not a status.
type GrantStatus struct{ value string }

var (
	Requested = GrantStatus{"requested"}
	Approved  = GrantStatus{"approved"}
	Rejected  = GrantStatus{"rejected"}
)

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGrantStatus(s string) GrantStatus { return GrantStatus{value: s} }

func (s GrantStatus) String() string { return s.value }

// GrantInput is a request as a person enters it.
type GrantInput struct {
	APIID string
	Scope string
	Mode  string
}

// GrantRequest is the checked GrantInput. The API is not looked up here.
type GrantRequest struct {
	API   APIID
	Scope ScopeName
	Mode  GrantMode
}

// ValidateGrant returns a *ValidationError with every violation of the fields' forms.
func ValidateGrant(in GrantInput) (GrantRequest, error) {
	var v Violations
	var out GrantRequest
	var err error
	out.API, err = NewAPIID(in.APIID)
	if err != nil {
		v.Add("api_id", &Violation{Kind: KindInvalidFormat})
	}
	out.Scope, err = NewScopeName(in.Scope)
	v.Add("scope", err)
	out.Mode, err = NewGrantMode(in.Mode)
	v.Add("mode", err)
	if err := v.Err(); err != nil {
		return GrantRequest{}, err
	}
	return out, nil
}
