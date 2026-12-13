package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// User is an account with a profile, plus the name of its organization (from the organization context).
type User struct {
	Account          *domain.Account
	OrganizationName *string
}

// UserQuery filters users. Empty fields do not filter.
type UserQuery struct {
	IDs            []int64
	Email          *string
	OrganizationID *int64
	OnlyUnassigned bool
	// Status is "active" (the default when empty), "deactivated" or "deleted" (ADR-013).
	Status string
	// IncludeAdmin keeps the startup admin, which lists leave out (as the Python version does).
	IncludeAdmin bool
}

// ProfileInput is a profile as sent by the user (missing values are nil).
type ProfileInput = domain.ProfileInput

func (s *Service) Users(ctx context.Context, q UserQuery) (_ []User, err error) {
	defer derrors.Wrap(&err, "account.Service.Users")
	status := domain.StatusActive
	if q.Status != "" {
		var err error
		if status, err = domain.ParseAccountStatus(q.Status); err != nil {
			return nil, ErrInvalidAccountStatus
		}
	}
	f := domain.UserFilter{Email: q.Email, OnlyUnassigned: q.OnlyUnassigned, Status: &status}
	for _, raw := range q.IDs {
		if id, err := domain.NewID(raw); err == nil {
			f.IDs = append(f.IDs, id)
		}
	}
	if len(q.IDs) > 0 && len(f.IDs) == 0 {
		return []User{}, nil // only invalid IDs: nothing matches
	}
	if q.OrganizationID != nil {
		org, err := domain.NewOrganizationID(*q.OrganizationID)
		if err != nil {
			return []User{}, nil
		}
		f.OrganizationID = &org
	}
	if !q.IncludeAdmin && s.d.AdminEmail != "" {
		f.ExcludeEmail = &s.d.AdminEmail
	}
	accounts, err := s.d.Accounts.List(ctx, f)
	if err != nil {
		return nil, err
	}
	return s.withOrganizationNames(ctx, accounts)
}

// AccountsByID returns the accounts with the IDs whatever their status, with or without a profile:
// the audit log names every account it records. Invalid and unknown IDs are left out.
func (s *Service) AccountsByID(ctx context.Context, ids []int64) (_ []*domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Service.AccountsByID")
	f := domain.UserFilter{WithoutProfile: true}
	for _, raw := range ids {
		if id, err := domain.NewID(raw); err == nil {
			f.IDs = append(f.IDs, id)
		}
	}
	if len(f.IDs) == 0 {
		return nil, nil
	}
	return s.d.Accounts.List(ctx, f)
}

func (s *Service) User(ctx context.Context, id int64) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.User")
	a, err := s.findUser(ctx, id)
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}

// RegisterProfile adds the signed-in user's profile after sign-up.
func (s *Service) RegisterProfile(ctx context.Context, actor principal.Principal, in ProfileInput) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.RegisterProfile")
	p, err := domain.NewProfile(in)
	if err != nil {
		return User{}, err
	}
	id, err := domain.NewID(actor.AccountID())
	if err != nil {
		return User{}, ErrAccountNotFound
	}
	a, err := s.update(ctx, id, func(a *domain.Account) error { return a.RegisterProfile(id, p) })
	if errors.Is(err, domain.ErrAccountNotFound) {
		return User{}, ErrAccountNotFound
	}
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}

// UpdateProfile replaces the signed-in user's profile. The organization stays.
func (s *Service) UpdateProfile(ctx context.Context, actor principal.Principal, in ProfileInput) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.UpdateProfile")
	p, err := domain.NewProfile(in)
	if err != nil {
		return User{}, err
	}
	a, err := s.updateUser(ctx, actor.AccountID(), func(a *domain.Account) error {
		if err := checkUser(a); err != nil {
			return err
		}
		return a.UpdateProfile(a.ID(), p)
	})
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}

// SetAdmin checks in the Python version's order: permission, own account, then existence.
func (s *Service) SetAdmin(ctx context.Context, actor principal.Principal, id int64, admin bool) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.SetAdmin")
	if !actor.IsAdmin() {
		return User{}, audit.Deny(ErrNotAllowedSetAdmin, adminAction(admin), userTargetID64(id))
	}
	if id == actor.AccountID() {
		return User{}, ErrCantSetOwnAdmin
	}
	by, err := domain.NewID(actor.AccountID())
	if err != nil {
		return User{}, err
	}
	a, err := s.updateUser(ctx, id, func(a *domain.Account) error {
		if err := checkChangeable(a); err != nil {
			return err
		}
		return a.SetAdmin(by, admin)
	})
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}

// SetActive deactivates the user or makes it active again (ADR-013). Deactivating also revokes every
// refresh session of the user, in the same transaction. Access tokens already issued stay valid
// until they expire.
//
// Deactivating the only active manager of active system users is refused with
// *UnmanagedSystemUsersError, unless force: then those system users are deactivated too. Reactivating
// the user does not reactivate them; their managers do that after checking them.
func (s *Service) SetActive(ctx context.Context, actor principal.Principal, id int64, active, force bool) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.SetActive")
	if !actor.IsAdmin() {
		return User{}, audit.Deny(ErrNotAllowedSetActive, activeAction(active), userTargetID64(id))
	}
	if id == actor.AccountID() {
		return User{}, ErrCantSetOwnActive
	}
	var a *domain.Account
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if a, err = s.findChangeable(ctx, id); err != nil {
			return err
		}
		if !active && s.d.AdminEmail != "" && strings.EqualFold(a.Email().String(), s.d.AdminEmail) {
			return ErrCantDeactivateAdmin
		}
		before := a.Status()
		action, changed := actionDeactivate, false
		if active {
			action, changed = actionReactivate, a.Reactivate()
		} else {
			changed = a.Deactivate(s.d.Now())
		}
		// Repeating the request changes nothing and records nothing.
		if !changed {
			return nil
		}
		if err := s.d.Accounts.Save(ctx, a); err != nil {
			return err
		}
		details := map[string]any{
			"before": map[string]any{"status": before.String()},
			"after":  map[string]any{"status": a.Status().String()},
		}
		if !active {
			stopped, err := s.stopSolelyManaged(ctx, actor, id, force)
			if err != nil {
				return err
			}
			if len(stopped) > 0 {
				details["deactivated_system_users"] = stopped
			}
			revoked, err := s.d.Sessions.RevokeAll(ctx, id)
			if err != nil {
				return err
			}
			details["revoked_sessions"] = revoked
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.UserActor(actor.AccountID()), Action: action, Target: userTarget(a),
			Result: audit.Success, Details: details,
		})
	})
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}

func (s *Service) AssignOrganization(ctx context.Context, actor principal.Principal, userID, organizationID int64) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.AssignOrganization")
	if !actor.IsAdmin() {
		return User{}, audit.DenyWith(ErrNotAllowedAssign, actionAssignOrganization, userTargetID64(userID),
			map[string]any{"organization_id": organizationID})
	}
	by, err := domain.NewID(actor.AccountID())
	if err != nil {
		return User{}, err
	}
	a, err := s.updateUser(ctx, userID, func(a *domain.Account) error {
		if err := checkChangeable(a); err != nil {
			return err
		}
		org, err := domain.NewOrganizationID(organizationID)
		if err != nil {
			return ErrOrganizationNotFound
		}
		exists, err := s.d.Organizations.Exists(ctx, organizationID)
		if err != nil {
			return err
		}
		if !exists {
			return ErrOrganizationNotFound
		}
		return a.AssignOrganization(by, org)
	})
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}

// UnassignOrganization removes the user from whatever organization it belongs to (as the Python version does).
func (s *Service) UnassignOrganization(ctx context.Context, actor principal.Principal, userID int64) (err error) {
	defer derrors.Wrap(&err, "account.Service.UnassignOrganization")
	if !actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedUnassign, actionUnassignOrganization, userTargetID64(userID))
	}
	by, err := domain.NewID(actor.AccountID())
	if err != nil {
		return err
	}
	_, err = s.updateUser(ctx, userID, func(a *domain.Account) error {
		if err := checkChangeable(a); err != nil {
			return err
		}
		return a.UnassignOrganization(by)
	})
	return err
}

// findUser returns an account that has a profile.
func (s *Service) findUser(ctx context.Context, id int64) (*domain.Account, error) {
	accountID, err := domain.NewID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	a, err := s.d.Accounts.FindByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, ErrUserNotFound
	}
	if err := checkUser(a); err != nil {
		return nil, err
	}
	return a, nil
}

// findChangeable is findUser for admin changes, which a deleted account does not take.
func (s *Service) findChangeable(ctx context.Context, id int64) (*domain.Account, error) {
	a, err := s.findUser(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkChangeable(a); err != nil {
		return nil, err
	}
	return a, nil
}

// checkUser fails unless the account has a profile.
func checkUser(a *domain.Account) error {
	if a.Profile() == nil {
		return ErrUserNotFound
	}
	return nil
}

// checkChangeable is checkUser for admin changes, which a deleted account does not take.
func checkChangeable(a *domain.Account) error {
	if err := checkUser(a); err != nil {
		return err
	}
	if a.IsDeleted() {
		return ErrUserDeleted
	}
	return nil
}

// updateUser is update for a user ID from the request: an invalid or unknown one is ErrUserNotFound.
func (s *Service) updateUser(ctx context.Context, id int64, change func(*domain.Account) error) (*domain.Account, error) {
	accountID, err := domain.NewID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	a, err := s.update(ctx, accountID, change)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return nil, ErrUserNotFound
	}
	return a, err
}

// update changes the account through the repository, which records its events, and returns it as saved.
func (s *Service) update(ctx context.Context, id domain.ID, change func(*domain.Account) error) (*domain.Account, error) {
	var updated *domain.Account
	err := s.d.Accounts.Update(ctx, id, func(a *domain.Account) error {
		if err := change(a); err != nil {
			return err
		}
		updated = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *Service) user(ctx context.Context, a *domain.Account) (User, error) {
	users, err := s.withOrganizationNames(ctx, []*domain.Account{a})
	if err != nil {
		return User{}, err
	}
	return users[0], nil
}

func (s *Service) withOrganizationNames(ctx context.Context, accounts []*domain.Account) ([]User, error) {
	var ids []int64
	for _, a := range accounts {
		if org := a.Profile().OrganizationID(); org != nil {
			ids = append(ids, org.Int64())
		}
	}
	names, err := s.d.Organizations.NamesOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	users := make([]User, 0, len(accounts))
	for _, a := range accounts {
		u := User{Account: a}
		if org := a.Profile().OrganizationID(); org != nil {
			if name, ok := names[org.Int64()]; ok {
				u.OrganizationName = &name
			}
		}
		users = append(users, u)
	}
	return users, nil
}

// stopSolelyManaged deactivates the active system users that only the account manages, if force, and
// returns their IDs. Inactive ones are already stopped and are left as they are.
func (s *Service) stopSolelyManaged(ctx context.Context, actor principal.Principal, id int64, force bool) ([]string, error) {
	refs, err := s.d.SystemUsers.SolelyManaged(ctx, id)
	if err != nil {
		return nil, err
	}
	var running []port.SystemUserRef
	for _, r := range refs {
		if r.Active {
			running = append(running, r)
		}
	}
	if len(running) > 0 && !force {
		return nil, &UnmanagedSystemUsersError{SystemUsers: running}
	}
	ids := make([]string, 0, len(running))
	for _, r := range running {
		if err := s.d.SystemUsers.Deactivate(ctx, actor.AccountID(), r.ID); err != nil {
			return nil, err
		}
		ids = append(ids, r.ID)
	}
	return ids, nil
}

// Delete removes the user for good (ADR-013 3). The row and the ID stay; the email and the employee
// number are kept as a record but are free for a new account. Like deactivating, it revokes every
// session; it also replaces the password with an unusable one, removes the admin flag, the
// verification code and the password links. Deleting a deleted user changes nothing.
//
// The user stops managing system users. Deleting the only active manager of system users is refused
// with *UnmanagedSystemUsersError, unless force: then those system users are deleted too, with their
// access keys (ADR-013 6).
func (s *Service) Delete(ctx context.Context, actor principal.Principal, id int64, force bool) (_ User, err error) {
	defer derrors.Wrap(&err, "account.Service.Delete")
	if !actor.IsAdmin() {
		return User{}, audit.Deny(ErrNotAllowedDelete, actionDelete, userTargetID64(id))
	}
	if id == actor.AccountID() {
		return User{}, ErrCantDeleteSelf
	}
	var a *domain.Account
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if a, err = s.findUser(ctx, id); err != nil {
			return err
		}
		if s.d.AdminEmail != "" && strings.EqualFold(a.Email().String(), s.d.AdminEmail) {
			return ErrCantDeleteAdmin
		}
		if a.IsDeleted() {
			return nil
		}
		refs, err := s.d.SystemUsers.SolelyManaged(ctx, id)
		if err != nil {
			return err
		}
		if len(refs) > 0 && !force {
			return &UnmanagedSystemUsersError{SystemUsers: refs}
		}
		deleted := make([]string, 0, len(refs))
		for _, r := range refs {
			if err := s.d.SystemUsers.Delete(ctx, actor.AccountID(), r.ID); err != nil {
				return err
			}
			deleted = append(deleted, r.ID)
		}
		if _, err := s.d.SystemUsers.RemoveManager(ctx, actor.AccountID(), id); err != nil {
			return err
		}

		before := a.Status()
		unusable, err := s.unusablePassword(ctx)
		if err != nil {
			return err
		}
		if _, err := a.Delete(s.d.Now(), unusable); err != nil {
			return err
		}
		if err := s.d.Accounts.Save(ctx, a); err != nil {
			return err
		}
		if err := s.d.PasswordTokens.DeleteAll(ctx, a.ID()); err != nil {
			return err
		}
		if err := s.d.Codes.Delete(ctx, a.ID()); err != nil {
			return err
		}
		revoked, err := s.d.Sessions.RevokeAll(ctx, id)
		if err != nil {
			return err
		}
		details := map[string]any{
			"before":           map[string]any{"status": before.String()},
			"after":            map[string]any{"status": a.Status().String()},
			"revoked_sessions": revoked,
		}
		if len(deleted) > 0 {
			details["deleted_system_users"] = deleted
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.UserActor(actor.AccountID()), Action: actionDelete, Target: userTarget(a),
			Result: audit.Success, Details: details,
		})
	})
	if err != nil {
		return User{}, err
	}
	return s.user(ctx, a)
}
