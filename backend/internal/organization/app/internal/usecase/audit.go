package usecase

import (
	"fmt"
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the organization context (ADR-012).
const (
	actionCreate = "organizations:create"
	actionDelete = "organizations:delete"
)

func organizationTarget(id int64) *audit.Target {
	return &audit.Target{Type: "organizations", ID: strconv.FormatInt(id, 10)}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.OrganizationAdded:
		return success(e.By, actionCreate, e.Organization, map[string]any{"name": e.Name.String(), "parent_id": parentValue(e.Parent)}), nil
	case domain.OrganizationRemoved:
		return success(e.By, actionDelete, e.Organization, map[string]any{"name": e.Name.String()}), nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}

func success(by domain.AccountID, action string, organization domain.ID, details map[string]any) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: action, Target: organizationTarget(organization.Int64()),
		Result: audit.Success, Details: details,
	}
}

// parentValue is nil for a top-level organization.
func parentValue(id *domain.ID) any {
	if id == nil {
		return nil
	}
	return id.Int64()
}
