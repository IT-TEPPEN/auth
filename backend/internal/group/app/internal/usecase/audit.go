package usecase

import (
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the group context (ADR-012, ADR-022 §5).
const (
	actionCreateGroup = "groups:create"
	actionUpdateGroup = "groups:update"
	actionDeleteGroup = "groups:delete"
	// actionReadGroup is recorded only when refused.
	actionReadGroup = "groups:read"
)

func groupTarget(id domain.GroupID) *audit.Target {
	return &audit.Target{Type: "groups", ID: id.String()}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.GroupCreated:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateGroup, Target: groupTarget(e.Group), Result: audit.Success,
			Details: map[string]any{"name": e.Name.String()},
		}, nil
	case domain.GroupChanged:
		// Only what changed.
		before, after := map[string]any{}, map[string]any{}
		if e.NameBefore != e.NameAfter {
			before["name"], after["name"] = e.NameBefore.String(), e.NameAfter.String()
		}
		if e.DescriptionBefore != e.DescriptionAfter {
			before["description"], after["description"] = e.DescriptionBefore.String(), e.DescriptionAfter.String()
		}
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionUpdateGroup, Target: groupTarget(e.Group), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.GroupDeleted:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionDeleteGroup, Target: groupTarget(e.Group), Result: audit.Success,
			Details: map[string]any{"name": e.Name.String()},
		}, nil
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない group のイベントです: %T", event)
}
