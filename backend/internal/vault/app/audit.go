package app

import (
	"fmt"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// Audit log actions of the vault context (ADR-012, ADR-016 §10). No record carries a secret.
const (
	actionCreateItem    = "secrets:create"
	actionReplaceSecret = "secrets:replace"
	// actionRotateSecret is recorded when it fails too: whoever rotates makes the auth app connect to
	// a host that people chose.
	actionRotateSecret = "secrets:rotate"
	actionUpdateItem   = "secrets:update"
	actionSuspendItem  = "secrets:suspend"
	actionResumeItem   = "secrets:resume"
	actionDeleteItem   = "secrets:delete"
	actionShareItem    = "secrets:share"
	actionUnshareItem  = "secrets:unshare"
	// actionReadItem is recorded only when refused.
	actionReadItem = "secrets:read"
	// actionTakeOut is recorded each time, refused or not (ADR-016 §10).
	actionTakeOut = "secrets:take_out"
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
	case domain.SecretReplaced:
		return itemEvent(e.By, actionReplaceSecret, e.Item, map[string]any{"version": e.Version}), nil
	case domain.SecretRotated:
		return rotationEvent(e.By, e.Item, map[string]any{"version": e.Version, "downstream": e.Downstream}), nil
	case domain.RotationFailed:
		failure := rotationEvent(e.By, e.Item, map[string]any{"downstream": e.Downstream})
		failure.Result, failure.Reason = audit.Failure, e.Reason
		return failure, nil
	case domain.RotationIntervalChanged:
		return itemEvent(e.By, actionUpdateItem, e.Item, map[string]any{
			"before": map[string]any{"rotation_interval_days": e.Before.Days()}, "after": map[string]any{"rotation_interval_days": e.After.Days()},
		}), nil
	case domain.ItemChanged:
		return itemEvent(e.By, actionUpdateItem, e.Item, map[string]any{
			"before": map[string]any{"usage": e.UsageBefore.String()}, "after": map[string]any{"usage": e.UsageAfter.String()},
		}), nil
	case domain.ItemSuspended:
		return itemEvent(e.By, actionSuspendItem, e.Item, nil), nil
	case domain.ItemResumed:
		return itemEvent(e.By, actionResumeItem, e.Item, nil), nil
	case domain.ItemDeleted:
		return itemEvent(e.By, actionDeleteItem, e.Item, map[string]any{"group_id": e.Group.String(), "name": e.Name.String()}), nil
	case domain.ItemShared:
		var expiresAt any
		if e.ExpiresAt != nil {
			expiresAt = e.ExpiresAt.UTC().Format(time.RFC3339)
		}
		return itemEvent(e.By, actionShareItem, e.Item, map[string]any{"group_id": e.Group.String(), "expires_at": expiresAt}), nil
	case domain.ItemUnshared:
		return itemEvent(e.By, actionUnshareItem, e.Item, map[string]any{"group_id": e.Group.String()}), nil
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない vault のイベントです: %T", event)
}

func itemEvent(by domain.AccountID, action string, item domain.ItemID, details map[string]any) audit.Event {
	return audit.Event{Actor: audit.UserActor(by.Int64()), Action: action, Target: itemTarget(item), Result: audit.Success, Details: details}
}

// rotationEvent: by is zero when the auth app rotated by itself.
func rotationEvent(by domain.AccountID, item domain.ItemID, details map[string]any) audit.Event {
	event := itemEvent(by, actionRotateSecret, item, details)
	if by.IsZero() {
		event.Actor = audit.SystemActor
	}
	return event
}
