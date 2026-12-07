package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// Account is the aggregate root. Its parts (credential, lock state, activity, profile) are named fields
// that own their rules; no embedding, so their methods are not promoted.
type Account struct {
	id         value.ID
	credential credential
	lock       lockState
	activity   activity
	admin      bool
	profile    *value.Profile // nil until the profile is registered
}

type credential struct {
	email         value.Email
	passwordHash  value.PasswordHash
	emailVerified bool
}

type lockState struct {
	locked   bool
	lockedAt *time.Time
}

// activity is set by admins (ADR-013), unlike the lock, which the user clears by resetting the password.
type activity struct {
	deactivatedAt *time.Time // nil while active
	deletedAt     *time.Time // nil unless deleted, which cannot be undone
}

// SignUp creates a self-registered account with an unverified email.
func SignUp(id value.ID, email value.Email, hash value.PasswordHash) (*Account, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if hash.IsZero() {
		return nil, value.ErrInvalidPasswordHash
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: hash}}, nil
}

// CreateByAdmin creates an account with a verified email and an unusable password,
// which the user replaces through the emailed link.
func CreateByAdmin(id value.ID, email value.Email, unusable value.PasswordHash, profile *value.Profile) (*Account, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if unusable.IsZero() {
		return nil, value.ErrInvalidPasswordHash
	}
	if profile == nil {
		return nil, errors.New("ユーザー情報が必要です")
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: unusable, emailVerified: true}, profile: profile}, nil
}

// NewAdmin creates the startup admin (verified email, profile "admin").
func NewAdmin(id value.ID, email value.Email, hash value.PasswordHash) (*Account, error) {
	a, err := CreateByAdmin(id, email, hash, value.AdminProfile())
	if err != nil {
		return nil, err
	}
	a.admin = true
	return a, nil
}

func (a *Account) ID() value.ID { return a.id }

func (a *Account) Email() value.Email { return a.credential.email }

func (a *Account) EmailVerified() bool { return a.credential.emailVerified }

func (a *Account) PasswordHash() value.PasswordHash { return a.credential.passwordHash }

func (a *Account) IsAdmin() bool { return a.admin }

func (a *Account) Profile() *value.Profile { return a.profile }

func (a *Account) Initialized() bool { return a.profile != nil }

// CanSignIn reports the lock only; IsActive is checked separately so that sign-in can record why it failed.
func (a *Account) CanSignIn() bool { return !a.lock.locked }

func (a *Account) Locked() bool { return a.lock.locked }

func (a *Account) IsActive() bool { return a.activity.deactivatedAt == nil && !a.IsDeleted() }

func (a *Account) IsDeleted() bool { return a.activity.deletedAt != nil }

func (a *Account) Status() value.AccountStatus {
	switch {
	case a.IsDeleted():
		return value.StatusDeleted
	case a.IsActive():
		return value.StatusActive
	}
	return value.StatusDeactivated
}

func (a *Account) DeactivatedAt() *time.Time { return a.activity.deactivatedAt }

func (a *Account) DeletedAt() *time.Time { return a.activity.deletedAt }

// Delete removes the account for good (ADR-013): it can no longer sign in, its password is replaced
// with an unusable one and it loses the admin flag. The email and the employee number stay as a
// record but are free for a new account. It reports whether the account was not deleted yet.
func (a *Account) Delete(now time.Time, unusable value.PasswordHash) (bool, error) {
	if a.IsDeleted() {
		return false, nil
	}
	if unusable.IsZero() {
		return false, value.ErrInvalidPasswordHash
	}
	a.activity.deletedAt = &now
	a.credential.passwordHash = unusable
	a.admin = false
	return true, nil
}

// Deactivate reports whether the account was active (a deleted account is not). Profile, admin flag and organization stay,
// so that reactivating restores the account as it was.
func (a *Account) Deactivate(now time.Time) bool {
	if !a.IsActive() {
		return false
	}
	a.activity.deactivatedAt = &now
	return true
}

// Reactivate reports whether the account was deactivated. A deleted account stays deleted.
func (a *Account) Reactivate() bool {
	if a.IsActive() || a.IsDeleted() {
		return false
	}
	a.activity.deactivatedAt = nil
	return true
}

func (a *Account) VerifyEmail() { a.credential.emailVerified = true }

// ChangePassword also unlocks the account (unlock by password reset).
func (a *Account) ChangePassword(hash value.PasswordHash) error {
	if hash.IsZero() {
		return value.ErrInvalidPasswordHash
	}
	a.credential.passwordHash = hash
	a.lock.locked = false
	return nil
}

// Rehash stores the same password with a newer scheme and keeps the lock state.
func (a *Account) Rehash(hash value.PasswordHash) error {
	if hash.IsZero() {
		return value.ErrInvalidPasswordHash
	}
	a.credential.passwordHash = hash
	return nil
}

func (a *Account) Lock(now time.Time) {
	a.lock = lockState{locked: true, lockedAt: &now}
}

// AddAdminProfile turns an account without a profile into the admin (startup only).
func (a *Account) AddAdminProfile() error {
	if err := a.RegisterProfile(value.AdminProfile()); err != nil {
		return err
	}
	a.admin = true
	return nil
}

// RegisterProfile adds the profile after sign-up. It belongs to no organization yet.
func (a *Account) RegisterProfile(p *value.Profile) error {
	if a.profile != nil {
		return ErrProfileExists
	}
	a.profile = p.WithOrganization(nil)
	return nil
}

// UpdateProfile replaces the profile but keeps the organization.
func (a *Account) UpdateProfile(p *value.Profile) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	a.profile = p.WithOrganization(a.profile.OrganizationID())
	return nil
}

func (a *Account) SetAdmin(admin bool) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	a.admin = admin
	return nil
}

func (a *Account) AssignOrganization(id value.OrganizationID) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	a.profile = a.profile.WithOrganization(&id)
	return nil
}

func (a *Account) UnassignOrganization() error {
	if a.profile == nil {
		return ErrNoProfile
	}
	a.profile = a.profile.WithOrganization(nil)
	return nil
}
