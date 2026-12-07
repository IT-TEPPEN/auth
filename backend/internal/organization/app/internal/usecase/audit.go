package usecase

import (
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the organization context (ADR-012).
const (
	actionCreate = "organizations:create"
	actionDelete = "organizations:delete"
)

func organizationTarget(id domain.ID) *audit.Target { return organizationTargetID(id.Int64()) }

func organizationTargetID(id int64) *audit.Target {
	return &audit.Target{Type: "organizations", ID: strconv.FormatInt(id, 10)}
}

func actorOf(actor Actor) audit.Actor { return audit.UserActor(actor.AccountID) }

// parentValue is nil for a top-level organization.
func parentValue(id *domain.ID) any {
	if id == nil {
		return nil
	}
	return id.Int64()
}
