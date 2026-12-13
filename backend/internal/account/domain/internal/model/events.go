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

// PasswordReset is a change through an emailed link, by whoever holds the link.
type PasswordReset struct{ Change }

type EmailVerified struct {
	By value.ID
	Change
}

func (LockedByFailures) accountEvent()       {}
func (ProfileRegistered) accountEvent()      {}
func (ProfileUpdated) accountEvent()         {}
func (AdminSet) accountEvent()               {}
func (OrganizationAssigned) accountEvent()   {}
func (OrganizationUnassigned) accountEvent() {}
func (PasswordChanged) accountEvent()        {}
func (PasswordReset) accountEvent()          {}
func (EmailVerified) accountEvent()          {}
