package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// PageSize is the number of events per page of the list.
const PageSize = 100

// ListAuditEventsUsecase returns a page of events, newest first. Only admins may read the audit
// log. Viewing is not recorded; a refusal is.
type ListAuditEventsUsecase struct{ deps ListAuditEventsDeps }

type ListAuditEventsDeps struct {
	AuditEventRepository domain.AuditEventRepository
	UserDirectoryPort    port.UserDirectoryPort
}

type ListAuditEventsInput struct {
	Actor principal.Principal
	FilterInput
}

type ListAuditEventsOutput struct {
	Events []Event
	// NextBeforeID is the BeforeID of the next (older) page, or 0 if this is the last one.
	NextBeforeID int64
}

func NewListAuditEventsUsecase(deps ListAuditEventsDeps) *ListAuditEventsUsecase {
	return &ListAuditEventsUsecase{deps: deps}
}

func (u *ListAuditEventsUsecase) Run(ctx context.Context, input ListAuditEventsInput) (_ ListAuditEventsOutput, err error) {
	defer derrors.Wrap(&err, "audit.ListAuditEventsUsecase.Run")
	filter, err := filterOf(input.FilterInput)
	if err != nil {
		return ListAuditEventsOutput{}, err
	}
	if !input.Actor.IsAdmin() {
		return ListAuditEventsOutput{}, audit.Deny(ErrNotAllowedList, actionList, nil)
	}
	if err := checkPeriod(filter); err != nil {
		return ListAuditEventsOutput{}, err
	}
	entries, err := u.deps.AuditEventRepository.Find(ctx, filter, PageSize+1)
	if err != nil {
		return ListAuditEventsOutput{}, err
	}
	var output ListAuditEventsOutput
	if len(entries) > PageSize {
		entries = entries[:PageSize]
		output.NextBeforeID = entries[PageSize-1].ID
	}
	output.Events, err = withUsers(ctx, u.deps.UserDirectoryPort, entries)
	if err != nil {
		return ListAuditEventsOutput{}, err
	}
	return output, nil
}
