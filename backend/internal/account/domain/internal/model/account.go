package model

import (
	"errors"
	"slices"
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
	// verificationCode is the code mailed to confirm the address; nil until one is issued.
	verificationCode *value.VerificationCode
	// passwordLinks are the links mailed (or handed out) to set the password.
	passwordLinks []PasswordToken
	events        []Event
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
	a := &Account{id: id, credential: credential{email: email, passwordHash: hash}}
	a.events = append(a.events, SignedUp{After: a.copy()})
	return a, nil
}

// CreateByAdmin creates an account with a verified email and an unusable password, which the user
// replaces through the link identified by firstLink (to be mailed).
func CreateByAdmin(id, by value.ID, email value.Email, unusable value.PasswordHash, profile *value.Profile,
	firstLink value.TokenSecret, now time.Time) (*Account, error) {
	a, err := withProfile(id, email, unusable, profile)
	if err != nil {
		return nil, err
	}
	link, err := NewPasswordToken(firstLink, value.PurposeNewUser, now)
	if err != nil {
		return nil, err
	}
	a.passwordLinks = []PasswordToken{link}
	a.events = append(a.events, CreatedByAdmin{By: by, After: a.copy(), Link: link})
	return a, nil
}

// NewAdmin creates the startup admin (verified email, profile "admin").
func NewAdmin(id value.ID, email value.Email, hash value.PasswordHash) (*Account, error) {
	a, err := withProfile(id, email, hash, value.AdminProfile())
	if err != nil {
		return nil, err
	}
	a.admin = true
	return a, nil
}

func withProfile(id value.ID, email value.Email, hash value.PasswordHash, profile *value.Profile) (*Account, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if hash.IsZero() {
		return nil, value.ErrInvalidPasswordHash
	}
	if profile == nil {
		return nil, errors.New("ユーザー情報が必要です")
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: hash, emailVerified: true}, profile: profile}, nil
}

func (a *Account) ID() value.ID { return a.id }

// Events are the changes made since the account was loaded or created.
func (a *Account) Events() []Event { return a.events }

func (a *Account) copy() Account {
	c := *a
	c.events = nil
	return c
}

func (a *Account) changeFrom(before Account) Change { return Change{Before: before, After: a.copy()} }

func (a *Account) Email() value.Email { return a.credential.email }

func (a *Account) EmailVerified() bool { return a.credential.emailVerified }

func (a *Account) PasswordHash() value.PasswordHash { return a.credential.passwordHash }

func (a *Account) IsAdmin() bool { return a.admin }

func (a *Account) Profile() *value.Profile { return a.profile }

func (a *Account) Initialized() bool { return a.profile != nil }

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
// with an unusable one, and it loses the admin flag, its links and its code. The email and the
// employee number stay as a record but are free for a new account. revokedSessions and
// deletedSystemUsers are what went with it in the other contexts. A deleted account is left as it is.
func (a *Account) Delete(by value.ID, now time.Time, unusable value.PasswordHash, revokedSessions int64, deletedSystemUsers []string) error {
	if a.IsDeleted() {
		return nil
	}
	if unusable.IsZero() {
		return value.ErrInvalidPasswordHash
	}
	before := a.copy()
	a.activity.deletedAt = &now
	a.credential.passwordHash = unusable
	a.admin = false
	a.passwordLinks = nil
	a.verificationCode = nil
	a.events = append(a.events, Deleted{
		By: by, Change: a.changeFrom(before), RevokedSessions: revokedSessions, DeletedSystemUsers: deletedSystemUsers,
	})
	return nil
}

// Deactivate stops the account; revokedSessions and stoppedSystemUsers are what stopped with it in the
// other contexts. Profile, admin flag and organization stay, so that reactivating restores the account
// as it was. An account that is not active is left as it is.
func (a *Account) Deactivate(by value.ID, now time.Time, revokedSessions int64, stoppedSystemUsers []string) {
	if !a.IsActive() {
		return
	}
	before := a.copy()
	a.activity.deactivatedAt = &now
	a.events = append(a.events, Deactivated{
		By: by, Change: a.changeFrom(before), RevokedSessions: revokedSessions, StoppedSystemUsers: stoppedSystemUsers,
	})
}

// Reactivate lets a deactivated account in again. An active or deleted account is left as it is.
func (a *Account) Reactivate(by value.ID) {
	if a.IsActive() || a.IsDeleted() {
		return
	}
	before := a.copy()
	a.activity.deactivatedAt = nil
	a.events = append(a.events, Reactivated{By: by, Change: a.changeFrom(before)})
}

// IssueVerificationCode replaces the code to be mailed to the account's address.
func (a *Account) IssueVerificationCode(by value.ID, code value.SixDigitCode, now time.Time) error {
	c, err := value.NewVerificationCode(code, now)
	if err != nil {
		return err
	}
	a.verificationCode = &c
	a.events = append(a.events, VerificationCodeReplaced{By: by, Account: a.id, Code: c})
	return nil
}

// VerifyEmail checks the input against the account's code and tells how it went: a mistake is not
// an error, because it is kept (counted, and recorded). After too many mistakes the code is
// reissued as reissue.
func (a *Account) VerifyEmail(by value.ID, input *string, now time.Time, reissue value.SixDigitCode) (value.CheckResult, error) {
	if a.verificationCode == nil {
		return value.CheckResult{}, ErrNoVerificationCode
	}
	result, code := a.verificationCode.Check(input, now)
	switch result {
	case value.CodeVerified:
		before := a.copy()
		a.credential.emailVerified = true
		a.events = append(a.events, EmailVerified{By: by, Change: a.changeFrom(before)})
		return result, nil
	case value.CodeMissing:
		a.events = append(a.events, EmailVerificationFailed{By: by, Account: a.id, Result: result})
		return result, nil
	case value.CodeReissue:
		code = code.Reissued(reissue, now)
	}
	a.verificationCode = &code
	a.events = append(a.events, EmailVerificationFailed{By: by, Account: a.id, Result: result, Code: &code})
	return result, nil
}

// PasswordLink returns the account's link for secret while it works: the account is active and the
// link unexpired and of one of the purposes.
func (a *Account) PasswordLink(secret value.TokenSecret, now time.Time, purposes ...value.PasswordTokenPurpose) (PasswordToken, bool) {
	if !a.IsActive() {
		return PasswordToken{}, false
	}
	for _, link := range a.passwordLinks {
		if link.works(secret, now, purposes) {
			return link, true
		}
	}
	return PasswordToken{}, false
}

// RequestPasswordReset issues a reset link identified by secret.
func (a *Account) RequestPasswordReset(secret value.TokenSecret, now time.Time) error {
	if !a.IsActive() {
		return ErrDeactivated
	}
	link, err := NewPasswordToken(secret, value.PurposeResetPassword, now)
	if err != nil {
		return err
	}
	a.passwordLinks = append(slices.Clip(a.passwordLinks), link)
	a.events = append(a.events, PasswordResetLinkIssued{Account: a.id, Link: link})
	return nil
}

// OpenPasswordLink uses up the link from an email identified by used, and issues in its place the
// link identified by next, which sets the password.
func (a *Account) OpenPasswordLink(used, next value.TokenSecret, now time.Time) error {
	link, ok := a.PasswordLink(used, now, value.LinkPurposes()...)
	if !ok {
		return ErrPasswordTokenNotFound
	}
	nextLink, err := NewPasswordToken(next, value.PurposeSetNewPassword, now)
	if err != nil {
		return err
	}
	a.passwordLinks = append(a.withoutLink(link), nextLink)
	a.events = append(a.events, PasswordLinkOpened{Account: a.id, Used: link, Next: nextLink})
	return nil
}

// withoutLink returns a new slice, so that copies made before keep their links.
func (a *Account) withoutLink(link PasswordToken) []PasswordToken {
	links := make([]PasswordToken, 0, len(a.passwordLinks))
	for _, l := range a.passwordLinks {
		if l.digest != link.digest {
			links = append(links, l)
		}
	}
	return links
}

// ChangePassword also unlocks the account.
func (a *Account) ChangePassword(by value.ID, hash value.PasswordHash) error {
	before := a.copy()
	if err := a.setPassword(hash); err != nil {
		return err
	}
	a.events = append(a.events, PasswordChanged{By: by, Change: a.changeFrom(before)})
	return nil
}

// ResetPassword is ChangePassword through the link identified by secret, which OpenPasswordLink
// issued. The link is used up.
// It unlocks the account too.
func (a *Account) ResetPassword(secret value.TokenSecret, hash value.PasswordHash, now time.Time) error {
	link, ok := a.PasswordLink(secret, now, value.PurposeSetNewPassword)
	if !ok {
		return ErrPasswordTokenNotFound
	}
	before := a.copy()
	if err := a.setPassword(hash); err != nil {
		return err
	}
	a.passwordLinks = a.withoutLink(link)
	a.events = append(a.events, PasswordReset{Change: a.changeFrom(before), Link: link})
	return nil
}

func (a *Account) setPassword(hash value.PasswordHash) error {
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

// SignIn lets the user in when the account is active, not locked and passwordMatches. Otherwise it
// returns SignInRefused with the first of these that fails.
func (a *Account) SignIn(passwordMatches bool) error {
	switch {
	case !a.IsActive():
		return SignInRefused{Reason: value.FailureDeactivated}
	case a.lock.locked:
		return SignInRefused{Reason: value.FailureLocked}
	case !passwordMatches:
		return SignInRefused{Reason: value.FailurePasswordIncorrect}
	}
	a.events = append(a.events, SignedIn{Account: a.id})
	return nil
}

func (a *Account) Lock(now time.Time) {
	before := a.copy()
	a.lock = lockState{locked: true, lockedAt: &now}
	a.events = append(a.events, LockedByFailures{Change: a.changeFrom(before)})
}

// AddAdminProfile turns an account without a profile into the admin (startup only).
func (a *Account) AddAdminProfile() error {
	if err := a.registerProfile(value.AdminProfile()); err != nil {
		return err
	}
	a.admin = true
	return nil
}

// RegisterProfile adds the profile after sign-up. It belongs to no organization yet.
func (a *Account) RegisterProfile(by value.ID, p *value.Profile) error {
	before := a.copy()
	if err := a.registerProfile(p); err != nil {
		return err
	}
	a.events = append(a.events, ProfileRegistered{By: by, Change: a.changeFrom(before)})
	return nil
}

func (a *Account) registerProfile(p *value.Profile) error {
	if a.profile != nil {
		return ErrProfileExists
	}
	a.profile = p.WithOrganization(nil)
	return nil
}

// UpdateProfile replaces the profile but keeps the organization.
func (a *Account) UpdateProfile(by value.ID, p *value.Profile) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	before := a.copy()
	a.profile = p.WithOrganization(a.profile.OrganizationID())
	a.events = append(a.events, ProfileUpdated{By: by, Change: a.changeFrom(before)})
	return nil
}

func (a *Account) SetAdmin(by value.ID, admin bool) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	before := a.copy()
	a.admin = admin
	a.events = append(a.events, AdminSet{By: by, Change: a.changeFrom(before)})
	return nil
}

func (a *Account) AssignOrganization(by value.ID, id value.OrganizationID) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	before := a.copy()
	a.profile = a.profile.WithOrganization(&id)
	a.events = append(a.events, OrganizationAssigned{By: by, Change: a.changeFrom(before)})
	return nil
}

func (a *Account) UnassignOrganization(by value.ID) error {
	if a.profile == nil {
		return ErrNoProfile
	}
	before := a.copy()
	a.profile = a.profile.WithOrganization(nil)
	a.events = append(a.events, OrganizationUnassigned{By: by, Change: a.changeFrom(before)})
	return nil
}
