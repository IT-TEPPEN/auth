package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ListApplicationSessionsUsecase lists the sessions of other applications: the actor's own, or
// everyone's (admins only).
type ListApplicationSessionsUsecase struct{ deps ListApplicationSessionsDeps }

type ListApplicationSessionsDeps struct {
	SessionListingPort port.SessionListingPort
	SubjectReaderPort  port.SubjectReaderPort
}

type ListApplicationSessionsInput struct {
	Actor    principal.Principal
	Everyone bool
}

type ListApplicationSessionsOutput struct {
	Sessions []SessionView
}

// SessionView is a refresh session with its owner, for the session lists.
type SessionView struct {
	port.SessionRow
	Owner *domain.Subject // nil if the account no longer exists
}

func NewListApplicationSessionsUsecase(deps ListApplicationSessionsDeps) *ListApplicationSessionsUsecase {
	return &ListApplicationSessionsUsecase{deps: deps}
}

func (u *ListApplicationSessionsUsecase) Run(ctx context.Context, input ListApplicationSessionsInput) (_ ListApplicationSessionsOutput, err error) {
	defer derrors.Wrap(&err, "session.ListApplicationSessionsUsecase.Run")
	var account *domain.AccountID
	if input.Everyone {
		if !input.Actor.IsAdmin() {
			return ListApplicationSessionsOutput{}, audit.Deny(ErrNotAllowedListAll, actionListAll, nil)
		}
	} else {
		id, err := domain.NewAccountID(input.Actor.AccountID())
		if err != nil {
			return ListApplicationSessionsOutput{Sessions: []SessionView{}}, nil
		}
		account = &id
	}
	rows, err := u.deps.SessionListingPort.ApplicationSessions(ctx, account)
	if err != nil {
		return ListApplicationSessionsOutput{}, err
	}
	owners := map[domain.AccountID]*domain.Subject{}
	views := make([]SessionView, 0, len(rows))
	for _, row := range rows {
		owner, ok := owners[row.AccountID]
		if !ok {
			if owner, err = u.deps.SubjectReaderPort.Subject(ctx, row.AccountID); err != nil {
				return ListApplicationSessionsOutput{}, err
			}
			owners[row.AccountID] = owner
		}
		views = append(views, SessionView{SessionRow: row, Owner: owner})
	}
	return ListApplicationSessionsOutput{Sessions: views}, nil
}
