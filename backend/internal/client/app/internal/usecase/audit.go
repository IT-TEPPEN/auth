package usecase

import (
	"fmt"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the client context (ADR-012).
const (
	actionCreateAPI = "apis:create"
	actionUpdateAPI = "apis:update"

	actionCreateApp   = "apps:create"
	actionUpdateApp   = "apps:update"
	actionAddOwner    = "apps:add_owner"
	actionRemoveOwner = "apps:remove_owner"
	// actionReadApp is recorded only when refused.
	actionReadApp = "apps:read"

	actionRequestGrant = "grants:request"
	actionApproveGrant = "grants:approve"
	actionRejectGrant  = "grants:reject"
	actionRevokeGrant  = "grants:revoke"
	// actionReadGrants is recorded only when refused.
	actionReadGrants = "grants:read"
)

func apiTarget(id domain.APIID) *audit.Target {
	return &audit.Target{Type: "apis", ID: id.String()}
}

func appTarget(id domain.AppID) *audit.Target {
	return &audit.Target{Type: "apps", ID: id.String()}
}

func grantTarget(id domain.GrantID) *audit.Target {
	return &audit.Target{Type: "grants", ID: id.String()}
}

// grantDetails name the grant, so that the record reads without the grant, which revoking removes.
func grantDetails(g domain.GrantFacts) map[string]any {
	return map[string]any{"app_id": g.App.String(), "api_id": g.API.String(), "scope": g.Scope.String(), "mode": g.Mode.String()}
}

func grantEvent(by domain.AccountID, action string, g domain.GrantFacts, details map[string]any) audit.Event {
	return audit.Event{Actor: audit.UserActor(by.Int64()), Action: action, Target: grantTarget(g.ID), Result: audit.Success, Details: details}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.APIRegistered:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"app_id": e.App.String(), "scopes": domain.ScopeNames(e.Scopes)},
		}, nil
	case domain.APIChanged:
		// Only what changed; scopes by their names, as they appear in tokens.
		before, after := map[string]any{}, map[string]any{}
		if e.NameBefore != e.NameAfter {
			before["name"], after["name"] = e.NameBefore.String(), e.NameAfter.String()
		}
		if e.DescriptionBefore != e.DescriptionAfter {
			before["description"], after["description"] = e.DescriptionBefore.String(), e.DescriptionAfter.String()
		}
		if scopesBefore, scopesAfter := domain.ScopeNames(e.ScopesBefore), domain.ScopeNames(e.ScopesAfter); !slices.Equal(scopesBefore, scopesAfter) {
			before["scopes"], after["scopes"] = scopesBefore, scopesAfter
		}
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionUpdateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.SelfAPICreated:
		return audit.Event{
			Actor: audit.SystemActor, Action: actionCreateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"scopes": domain.ScopeNames(e.Scopes)},
		}, nil
	case domain.SelfAPIChanged:
		// Only what changed. Names and descriptions are not recorded: they carry no permission.
		before, after := map[string]any{}, map[string]any{}
		if scopesBefore, scopesAfter := domain.ScopeNames(e.ScopesBefore), domain.ScopeNames(e.ScopesAfter); !slices.Equal(scopesBefore, scopesAfter) {
			before["scopes"], after["scopes"] = scopesBefore, scopesAfter
		}
		return audit.Event{
			Actor: audit.SystemActor, Action: actionUpdateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.AppCreated:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateApp, Target: appTarget(e.App), Result: audit.Success,
			Details: map[string]any{"name": e.Name.String()},
		}, nil
	case domain.AppChanged:
		// Only what changed.
		before, after := map[string]any{}, map[string]any{}
		if e.NameBefore != e.NameAfter {
			before["name"], after["name"] = e.NameBefore.String(), e.NameAfter.String()
		}
		if e.DescriptionBefore != e.DescriptionAfter {
			before["description"], after["description"] = e.DescriptionBefore.String(), e.DescriptionAfter.String()
		}
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionUpdateApp, Target: appTarget(e.App), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.OwnerAdded:
		return ownership(e.By, actionAddOwner, e.App, e.Account), nil
	case domain.OwnerRemoved:
		return ownership(e.By, actionRemoveOwner, e.App, e.Account), nil
	case domain.GrantRequested:
		return grantEvent(e.By, actionRequestGrant, e.Grant, grantDetails(e.Grant)), nil
	case domain.GrantApproved:
		return grantEvent(e.By, actionApproveGrant, e.Grant, grantDetails(e.Grant)), nil
	case domain.GrantApprovedOnRequest:
		return audit.Event{Actor: audit.SystemActor, Action: actionApproveGrant, Target: grantTarget(e.Grant.ID), Result: audit.Success, Details: grantDetails(e.Grant)}, nil
	case domain.GrantRejected:
		return grantEvent(e.By, actionRejectGrant, e.Grant, grantDetails(e.Grant)), nil
	case domain.GrantRevoked:
		details := grantDetails(e.Grant)
		details["status"] = e.Status.String()
		return grantEvent(e.By, actionRevokeGrant, e.Grant, details), nil
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない client のイベントです: %T", event)
}

func ownership(by domain.AccountID, action string, app domain.AppID, account domain.AccountID) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: action, Target: appTarget(app), Result: audit.Success,
		Details: map[string]any{"account_id": account.Int64()},
	}
}
