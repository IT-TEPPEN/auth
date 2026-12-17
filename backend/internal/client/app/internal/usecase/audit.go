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
)

func apiTarget(id domain.APIID) *audit.Target {
	return &audit.Target{Type: "apis", ID: id.String()}
}

func appTarget(id domain.AppID) *audit.Target {
	return &audit.Target{Type: "apps", ID: id.String()}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.APIRegistered:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"app_id": e.App.String(), "identifier": e.Identifier.String(), "scopes": domain.ScopeNames(e.Scopes)},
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
			Details: map[string]any{"identifier": e.Identifier.String(), "scopes": domain.ScopeNames(e.Scopes)},
		}, nil
	case domain.SelfAPIChanged:
		// Only what changed. Names and descriptions are not recorded: they carry no permission.
		before, after := map[string]any{}, map[string]any{}
		if e.IdentifierBefore != e.IdentifierAfter {
			before["identifier"], after["identifier"] = e.IdentifierBefore.String(), e.IdentifierAfter.String()
		}
		if scopesBefore, scopesAfter := domain.ScopeNames(e.ScopesBefore), domain.ScopeNames(e.ScopesAfter); !slices.Equal(scopesBefore, scopesAfter) {
			before["scopes"], after["scopes"] = scopesBefore, scopesAfter
		}
		return audit.Event{
			Actor: audit.SystemActor, Action: actionUpdateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.APIIdentifierReissued:
		return audit.Event{
			Actor: audit.SystemActor, Action: actionUpdateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{
				"before": map[string]any{"identifier": e.IdentifierBefore.String()},
				"after":  map[string]any{"identifier": e.IdentifierAfter.String()},
			},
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
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない client のイベントです: %T", event)
}

func ownership(by domain.AccountID, action string, app domain.AppID, account domain.AccountID) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: action, Target: appTarget(app), Result: audit.Success,
		Details: map[string]any{"account_id": account.Int64()},
	}
}
