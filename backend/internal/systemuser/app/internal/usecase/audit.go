package usecase

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// Audit log actions of the system user context (ADR-012). Renaming and changing the application
// URLs are one action, with the changed fields in the details.
const (
	actionCreate        = "system_users:create"
	actionUpdate        = "system_users:update"
	actionDelete        = "system_users:delete"
	actionDeactivate    = "system_users:deactivate"
	actionReactivate    = "system_users:reactivate"
	actionAddManager    = "system_users:add_manager"
	actionRemoveManager = "system_users:remove_manager"
	actionCreateKey     = "access_keys:create"
	actionUpdateKey     = "access_keys:update"
	actionDeleteKey     = "access_keys:delete"
)

func systemUserTarget(id string) *audit.Target { return &audit.Target{Type: "system_users", ID: id} }

func accessKeyTarget(id string) *audit.Target { return &audit.Target{Type: "access_keys", ID: id} }

func urlStrings(u *domain.SystemUser) []string {
	urls := u.ApplicationURLs()
	out := make([]string, len(urls))
	for i, url := range urls {
		out[i] = url.String()
	}
	return out
}

// timeValue is nil for a key that does not expire.
func timeValue(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}
