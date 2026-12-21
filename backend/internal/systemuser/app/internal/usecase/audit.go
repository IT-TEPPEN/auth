package usecase

import (
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// Audit log actions of the system user context (ADR-012).
const (
	actionRead          = "system_users:read"
	actionCreate        = "system_users:create"
	actionUpdate        = "system_users:update"
	actionDelete        = "system_users:delete"
	actionDeactivate    = "system_users:deactivate"
	actionReactivate    = "system_users:reactivate"
	actionAddManager    = "system_users:add_manager"
	actionRemoveManager = "system_users:remove_manager"
)

func systemUserTarget(id string) *audit.Target { return &audit.Target{Type: "system_users", ID: id} }

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.SystemUserCreated:
		return success(e.By, actionCreate, systemUserTarget(e.SystemUser.String()),
			map[string]any{"app_id": e.App.String(), "name": e.Name.String()}), nil
	case domain.SystemUserRenamed:
		return success(e.By, actionUpdate, systemUserTarget(e.SystemUser.String()), map[string]any{
			"before": map[string]any{"name": e.Before.String()}, "after": map[string]any{"name": e.After.String()},
		}), nil
	case domain.ScopesChanged:
		return success(e.By, actionUpdate, systemUserTarget(e.SystemUser.String()), map[string]any{
			"before": map[string]any{"scopes": scopeDetails(e.Before)}, "after": map[string]any{"scopes": scopeDetails(e.After)},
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
	case domain.ManagerAdded:
		return success(e.By, actionAddManager, systemUserTarget(e.SystemUser.String()),
			map[string]any{"account_id": e.Account.Int64()}), nil
	case domain.ManagerRemoved:
		return success(e.By, actionRemoveManager, systemUserTarget(e.SystemUser.String()),
			map[string]any{"account_id": e.Account.Int64()}), nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}

func scopeDetails(scopes []domain.Scope) []map[string]any {
	out := make([]map[string]any, len(scopes))
	for i, scope := range scopes {
		out[i] = map[string]any{"api_id": scope.API(), "scope": scope.Name()}
	}
	return out
}

func success(by domain.AccountID, action string, target *audit.Target, details map[string]any) audit.Event {
	return audit.Event{Actor: audit.UserActor(by.Int64()), Action: action, Target: target, Result: audit.Success, Details: details}
}
