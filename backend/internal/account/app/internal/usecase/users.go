package usecase

import (
	"context"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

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

// findUser returns an account that has a profile.
func (s *Service) findUser(ctx context.Context, id int64) (*domain.Account, error) {
	accountID, err := userID(id)
	if err != nil {
		return nil, err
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
	return userOf(ctx, s.d.Organizations, a)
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
		unusable, err := unusablePassword(ctx, s.d.Hasher)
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
