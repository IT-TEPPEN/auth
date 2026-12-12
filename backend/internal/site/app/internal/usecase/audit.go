package usecase

import (
	"fmt"
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// Audit log actions of the site context (ADR-012).
const (
	actionCreate = "sites:create"
	actionDelete = "sites:delete"
)

func siteTarget(id int64) *audit.Target {
	return &audit.Target{Type: "sites", ID: strconv.FormatInt(id, 10)}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.SiteCreated:
		return success(e.By, actionCreate, e.Site, e.URL), nil
	case domain.SiteDeleted:
		return success(e.By, actionDelete, e.Site, e.URL), nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}

func success(by domain.AccountID, action string, site domain.ID, url domain.URL) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: action, Target: siteTarget(site.Int64()), Result: audit.Success,
		Details: map[string]any{"url": url.String()},
	}
}
