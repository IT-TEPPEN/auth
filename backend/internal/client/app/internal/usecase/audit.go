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
)

func apiTarget(id domain.APIID) *audit.Target {
	return &audit.Target{Type: "apis", ID: id.String()}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.APIRegistered:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"identifier": e.Identifier.String(), "scopes": domain.ScopeNames(e.Scopes)},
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
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない client のイベントです: %T", event)
}
