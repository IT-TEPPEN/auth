package usecase

import (
	"context"
	"reflect"
	"strconv"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the account context (ADR-012).
const (
	actionSignIn = "auth:sign_in"

	actionCreate               = "users:create"
	actionLock                 = "users:lock"
	actionDeactivate           = "users:deactivate"
	actionReactivate           = "users:reactivate"
	actionDelete               = "users:delete"
	actionSendVerificationCode = "users:send_verification_code"
	actionVerifyEmail          = "users:verify_email"
	actionChangePassword       = "users:change_password"
	actionRequestPasswordReset = "users:request_password_reset"
	actionOpenPasswordLink     = "users:open_password_link"
	actionSetPassword          = "users:set_password"
	actionRegisterProfile      = "users:register_profile"
	actionUpdateProfile        = "users:update_profile"
	actionGrantAdmin           = "users:grant_admin"
	actionRevokeAdmin          = "users:revoke_admin"
	actionAssignOrganization   = "users:assign_organization"
	actionUnassignOrganization = "users:unassign_organization"
)

func userTarget(a *domain.Account) *audit.Target {
	return userTargetID(a.ID())
}

func userTargetID(id domain.ID) *audit.Target { return userTargetID64(id.Int64()) }

// userTargetID64 names a user by an ID from the request, which may not exist.
func userTargetID64(id int64) *audit.Target {
	return &audit.Target{Type: "users", ID: strconv.FormatInt(id, 10)}
}

func adminAction(admin bool) string {
	if admin {
		return actionGrantAdmin
	}
	return actionRevokeAdmin
}

func activeAction(active bool) string {
	if active {
		return actionReactivate
	}
	return actionDeactivate
}

func actorOf(actor Actor) audit.Actor { return audit.UserActor(actor.AccountID) }

// failureCode turns the reason stored in sign_in_attempts ("incorrect password") into a code.
func failureCode(r domain.FailureReason) string {
	return strings.ReplaceAll(r.String(), " ", "_")
}

// accountFields are the values of an account kept in the audit log: everything but the password.
func accountFields(a *domain.Account) map[string]any {
	f := map[string]any{
		"email":          a.Email().String(),
		"email_verified": a.EmailVerified(),
		"is_admin":       a.IsAdmin(),
		"is_locked":      a.Locked(),
		"status":         a.Status().String(),
	}
	p := a.Profile()
	if p == nil {
		return f
	}
	f["employee_num"] = p.EmployeeNum().String()
	f["last_name"] = p.LastName().String()
	f["first_name"] = p.FirstName().String()
	f["phs_number"] = nil
	if phs := p.PhsNumber(); phs != nil {
		f["phs_number"] = phs.String()
	}
	f["organization_id"] = nil
	if org := p.OrganizationID(); org != nil {
		f["organization_id"] = org.Int64()
	}
	return f
}

// changes keeps the fields that differ, as {"before": ..., "after": ...}. A field missing on one
// side (no profile yet) is nil there. Nothing changed gives nil.
func changes(before, after map[string]any) map[string]any {
	b, a := map[string]any{}, map[string]any{}
	for k, v := range after {
		if old, ok := before[k]; !ok || !reflect.DeepEqual(old, v) {
			b[k], a[k] = before[k], v
		}
	}
	for k, v := range before {
		if _, ok := after[k]; !ok {
			b[k], a[k] = v, nil
		}
	}
	if len(a) == 0 {
		return nil
	}
	return map[string]any{"before": b, "after": a}
}

// updateAndRecord saves the account and its audit record together: neither without the other.
func (s *Service) updateAndRecord(ctx context.Context, a *domain.Account, e audit.Event) error {
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Accounts.Update(ctx, a); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, e)
	})
}
