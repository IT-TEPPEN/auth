package usecase

import (
	"fmt"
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

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.SignedUp:
		return audit.Event{
			Actor: audit.AnonymousActor, Action: actionCreate, Target: userTarget(&e.After), Result: audit.Success,
			Details: map[string]any{"after": accountFields(&e.After)},
		}, nil
	case domain.CreatedByAdmin:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreate, Target: userTarget(&e.After), Result: audit.Success,
			Details: map[string]any{"after": accountFields(&e.After)},
		}, nil
	case domain.Deactivated:
		details := statusChange(e.Change)
		if len(e.StoppedSystemUsers) > 0 {
			details["deactivated_system_users"] = e.StoppedSystemUsers
		}
		details["revoked_sessions"] = e.RevokedSessions
		return statusEvent(e.By, actionDeactivate, e.Change, details), nil
	case domain.Reactivated:
		return statusEvent(e.By, actionReactivate, e.Change, statusChange(e.Change)), nil
	case domain.Deleted:
		details := statusChange(e.Change)
		details["revoked_sessions"] = e.RevokedSessions
		if len(e.DeletedSystemUsers) > 0 {
			details["deleted_system_users"] = e.DeletedSystemUsers
		}
		return statusEvent(e.By, actionDelete, e.Change, details), nil
	case domain.SignedIn:
		return audit.Event{
			Actor: audit.UserActor(e.Account.Int64()), Action: actionSignIn, Target: userTargetID(e.Account), Result: audit.Success,
		}, nil
	case domain.LockedByFailures:
		return changeEvent(audit.SystemActor, actionLock, e.Change), nil
	case domain.ProfileRegistered:
		return changeEvent(audit.UserActor(e.By.Int64()), actionRegisterProfile, e.Change), nil
	case domain.ProfileUpdated:
		return changeEvent(audit.UserActor(e.By.Int64()), actionUpdateProfile, e.Change), nil
	case domain.AdminSet:
		return changeEvent(audit.UserActor(e.By.Int64()), adminAction(e.After.IsAdmin()), e.Change), nil
	case domain.OrganizationAssigned:
		return changeEvent(audit.UserActor(e.By.Int64()), actionAssignOrganization, e.Change), nil
	case domain.OrganizationUnassigned:
		return changeEvent(audit.UserActor(e.By.Int64()), actionUnassignOrganization, e.Change), nil
	case domain.PasswordChanged:
		return changeEvent(audit.UserActor(e.By.Int64()), actionChangePassword, e.Change), nil
	case domain.PasswordReset:
		return changeEvent(audit.AnonymousActor, actionSetPassword, e.Change), nil
	case domain.EmailVerified:
		return changeEvent(audit.UserActor(e.By.Int64()), actionVerifyEmail, e.Change), nil
	case domain.EmailVerificationFailed:
		// Failures are recorded: the code has only 6 digits.
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionVerifyEmail, Target: userTargetID(e.Account),
			Result: audit.Failure, Reason: verificationFailure(e.Result),
		}, nil
	case domain.VerificationCodeReplaced:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionSendVerificationCode, Target: userTargetID(e.Account),
			Result: audit.Success,
		}, nil
	case domain.PasswordResetLinkIssued:
		return audit.Event{
			Actor: audit.AnonymousActor, Action: actionRequestPasswordReset, Target: userTargetID(e.Account), Result: audit.Success,
		}, nil
	case domain.PasswordLinkOpened:
		// The purpose tells a reset from the first password of a user an admin created.
		return audit.Event{
			Actor: audit.AnonymousActor, Action: actionOpenPasswordLink, Target: userTargetID(e.Account),
			Result: audit.Success, Details: map[string]any{"purpose": e.Used.Purpose().String()},
		}, nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}

func verificationFailure(r domain.CheckResult) string {
	switch r {
	case domain.CodeMissing:
		return "code_missing"
	case domain.CodeMismatch:
		return "code_mismatch"
	}
	return "code_reissued"
}

// statusChange is the details of a change of status: only the status, before and after.
func statusChange(c domain.Change) map[string]any {
	return map[string]any{
		"before": map[string]any{"status": c.Before.Status().String()},
		"after":  map[string]any{"status": c.After.Status().String()},
	}
}

func statusEvent(by domain.ID, action string, c domain.Change, details map[string]any) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: action, Target: userTarget(&c.After), Result: audit.Success, Details: details,
	}
}

func changeEvent(actor audit.Actor, action string, c domain.Change) audit.Event {
	return audit.Event{
		Actor: actor, Action: action, Target: userTarget(&c.After), Result: audit.Success,
		Details: changes(accountFields(&c.Before), accountFields(&c.After)),
	}
}
