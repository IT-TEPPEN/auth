package usecase

import (
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the site context (ADR-012).
const (
	actionCreate = "sites:create"
	actionDelete = "sites:delete"
)

func siteTarget(id int64) *audit.Target {
	return &audit.Target{Type: "sites", ID: strconv.FormatInt(id, 10)}
}

func actorOf(actor Actor) audit.Actor { return audit.UserActor(actor.AccountID) }
