package usecase

import (
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// Audit log actions of the vault context (ADR-012, ADR-016 §10). No record carries a secret.
const (
	actionCreateItem = "secrets:create"
	// actionReadItem is recorded only when refused.
	actionReadItem = "secrets:read"
)

func itemTarget(id domain.ItemID) *audit.Target {
	return &audit.Target{Type: "secrets", ID: id.String()}
}

// groupTarget is the target of a refused registration: there is no item yet.
func groupTarget(id domain.GroupID) *audit.Target {
	return &audit.Target{Type: "groups", ID: id.String()}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.ItemCreated:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateItem, Target: itemTarget(e.Item), Result: audit.Success,
			Details: map[string]any{"group_id": e.Group.String(), "kind": e.Kind.String(), "name": e.Name.String(), "usage": e.Usage.String()},
		}, nil
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない vault のイベントです: %T", event)
}
