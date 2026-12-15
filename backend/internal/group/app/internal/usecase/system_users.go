package usecase

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// SystemUsersDeps, SystemUsersInput and SystemUsersOutput are shared by the use cases that put
// system users in a group and take them out.
type SystemUsersDeps struct {
	GroupRepository domain.GroupRepository
	SystemUserPort  port.SystemUserPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SystemUsersInput struct {
	Actor        principal.Principal
	GroupID      string // from the path
	SystemUserID string
}

type SystemUsersOutput struct {
	Group *domain.Group // after the change
}

func systemUsersWithNow(deps SystemUsersDeps) SystemUsersDeps {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return deps
}
