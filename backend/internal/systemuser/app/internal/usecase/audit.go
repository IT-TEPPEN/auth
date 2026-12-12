package usecase

import (
	"fmt"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// Audit log actions of the system user context (ADR-012). Renaming and changing the application
// URLs are one action, with the changed fields in the details.
const (
	actionCreate        = "system_users:create"
	actionUpdate        = "system_users:update"
	actionDelete        = "system_users:delete"
	actionDeactivate    = "system_users:deactivate"
	actionReactivate    = "system_users:reactivate"
	actionAddManager    = "system_users:add_manager"
	actionRemoveManager = "system_users:remove_manager"
	actionCreateKey     = "access_keys:create"
	actionUpdateKey     = "access_keys:update"
	actionDeleteKey     = "access_keys:delete"
)

func systemUserTarget(id string) *audit.Target { return &audit.Target{Type: "system_users", ID: id} }

func accessKeyTarget(id string) *audit.Target { return &audit.Target{Type: "access_keys", ID: id} }

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.SystemUserCreated:
		return success(e.By, actionCreate, systemUserTarget(e.SystemUser.String()),
			map[string]any{"name": e.Name.String(), "application_urls": urlStrings(e.ApplicationURLs)}), nil
	case domain.SystemUserRenamed:
		return success(e.By, actionUpdate, systemUserTarget(e.SystemUser.String()), map[string]any{
			"before": map[string]any{"name": e.Before.String()}, "after": map[string]any{"name": e.After.String()},
		}), nil
	case domain.ApplicationURLsChanged:
		return success(e.By, actionUpdate, systemUserTarget(e.SystemUser.String()), map[string]any{
			"before": map[string]any{"application_urls": urlStrings(e.Before)},
			"after":  map[string]any{"application_urls": urlStrings(e.After)},
		}), nil
	case domain.SystemUserActiveChanged:
		action := actionDeactivate
		if e.Active {
			action = actionReactivate
		}
		return success(e.By, action, systemUserTarget(e.SystemUser.String()), map[string]any{
			"before": map[string]any{"is_active": !e.Active}, "after": map[string]any{"is_active": e.Active},
		}), nil
	case domain.SystemUserDeleted:
		return success(e.By, actionDelete, systemUserTarget(e.SystemUser.String()),
			map[string]any{"name": e.Name.String()}), nil
	case domain.SystemUserDeletedWithAccessKeys:
		return success(e.By, actionDelete, systemUserTarget(e.SystemUser.String()),
			map[string]any{"name": e.Name.String(), "removed_access_keys": e.RemovedAccessKeys}), nil
	case domain.ManagerAdded:
		return success(e.By, actionAddManager, systemUserTarget(e.SystemUser.String()),
			map[string]any{"account_id": e.Account.Int64()}), nil
	case domain.ManagerRemoved:
		return success(e.By, actionRemoveManager, systemUserTarget(e.SystemUser.String()),
			map[string]any{"account_id": e.Account.Int64()}), nil
	case domain.AccessKeyIssued:
		return success(e.By, actionCreateKey, accessKeyTarget(e.AccessKey.String()), map[string]any{
			"system_user_id": e.SystemUser.String(), "name": e.Name.String(), "expires_at": timeValue(e.ExpiresAt),
		}), nil
	case domain.AccessKeyActiveChanged:
		return success(e.By, actionUpdateKey, accessKeyTarget(e.AccessKey.String()), map[string]any{
			"system_user_id": e.SystemUser.String(),
			"before":         map[string]any{"is_active": !e.Active}, "after": map[string]any{"is_active": e.Active},
		}), nil
	case domain.AccessKeyRemoved:
		return success(e.By, actionDeleteKey, accessKeyTarget(e.AccessKey.String()),
			map[string]any{"system_user_id": e.SystemUser.String(), "name": e.Name.String()}), nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}

func success(by domain.AccountID, action string, target *audit.Target, details map[string]any) audit.Event {
	return audit.Event{Actor: audit.UserActor(by.Int64()), Action: action, Target: target, Result: audit.Success, Details: details}
}

func urlStrings(urls []domain.ApplicationURL) []string {
	out := make([]string, len(urls))
	for i, url := range urls {
		out[i] = url.String()
	}
	return out
}

// timeValue is nil for a key that does not expire.
func timeValue(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}
