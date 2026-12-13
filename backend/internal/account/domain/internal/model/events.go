package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

// Event is a change to an account.
type Event interface{ accountEvent() }

// Change is the account before and after an event.
type Change struct{ Before, After Account }

// LockedByFailures is the lock after consecutive sign-in failures; nobody does it.
type LockedByFailures struct{ Change }

type ProfileRegistered struct {
	By value.ID
	Change
}

type ProfileUpdated struct {
	By value.ID
	Change
}

// AdminSet grants the admin flag or revokes it, whichever After.IsAdmin tells.
type AdminSet struct {
	By value.ID
	Change
}

type OrganizationAssigned struct {
	By value.ID
	Change
}

type OrganizationUnassigned struct {
	By value.ID
	Change
}

// PasswordChanged is a change by the user, who knows the current password.
type PasswordChanged struct {
	By value.ID
	Change
}

// SignedUp is an account that its user created.
type SignedUp struct {
	After Account
}

// CreatedByAdmin is an account that an admin created, with the link that sets its first password.
type CreatedByAdmin struct {
	By    value.ID
	After Account
	Link  PasswordToken
}

// Deactivated is an account an admin stopped, with what stopped with it in the other contexts
// (ADR-023: recorded together).
type Deactivated struct {
	By value.ID
	Change
	RevokedSessions    int64
	StoppedSystemUsers []string
}

// Reactivated is an account an admin let in again.
type Reactivated struct {
	By value.ID
	Change
}

// Deleted is an account an admin removed for good, with what went with it in the other contexts.
type Deleted struct {
	By value.ID
	Change
	RevokedSessions    int64
	DeletedSystemUsers []string
}

// SignedIn is a successful sign-in.
type SignedIn struct {
	Account value.ID
}

// PasswordReset is a change through a link that PasswordLinkOpened issued, by whoever holds the link.
// The link is used up.
type PasswordReset struct {
	Change
	Link PasswordToken
}

// PasswordResetLinkIssued is a reset link for the account, issued to whoever asked.
type PasswordResetLinkIssued struct {
	Account value.ID
	Link    PasswordToken
}

// PasswordLinkOpened trades a link from an email for Next, which sets the password.
type PasswordLinkOpened struct {
	Account value.ID
	Used    PasswordToken
	Next    PasswordToken
}

// VerificationCodeReplaced is a new code for the account, which replaces the one it had.
type VerificationCodeReplaced struct {
	By      value.ID
	Account value.ID
	Code    value.VerificationCode
}

// EmailVerificationFailed is a wrong or missing code. Code is the code to keep (its failures counted,
// or reissued), nil when it did not change.
type EmailVerificationFailed struct {
	By      value.ID
	Account value.ID
	Result  value.CheckResult
	Code    *value.VerificationCode
}

type EmailVerified struct {
	By value.ID
	Change
}

func (LockedByFailures) accountEvent()         {}
func (ProfileRegistered) accountEvent()        {}
func (ProfileUpdated) accountEvent()           {}
func (AdminSet) accountEvent()                 {}
func (OrganizationAssigned) accountEvent()     {}
func (OrganizationUnassigned) accountEvent()   {}
func (PasswordChanged) accountEvent()          {}
func (PasswordReset) accountEvent()            {}
func (SignedUp) accountEvent()                 {}
func (CreatedByAdmin) accountEvent()           {}
func (SignedIn) accountEvent()                 {}
func (Deactivated) accountEvent()              {}
func (Reactivated) accountEvent()              {}
func (Deleted) accountEvent()                  {}
func (EmailVerified) accountEvent()            {}
func (PasswordResetLinkIssued) accountEvent()  {}
func (PasswordLinkOpened) accountEvent()       {}
func (VerificationCodeReplaced) accountEvent() {}
func (EmailVerificationFailed) accountEvent()  {}
