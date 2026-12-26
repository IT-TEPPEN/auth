package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ExportLimit caps one CSV file; a wider period has to be split.
const ExportLimit = 10000

// ExportAuditEventsUsecase returns every event the filter selects, newest first, for a CSV file.
// Only admins may export. Exporting is recorded, with the filter and the number of events.
type ExportAuditEventsUsecase struct{ deps ExportAuditEventsDeps }

type ExportAuditEventsDeps struct {
	AuditEventRepository domain.AuditEventRepository
	UserDirectoryPort    port.UserDirectoryPort
	AuditLogPort         port.AuditLogPort
}

type ExportAuditEventsInput struct {
	Actor principal.Principal
	FilterInput
}

type ExportAuditEventsOutput struct {
	Events []Event
}

func NewExportAuditEventsUsecase(deps ExportAuditEventsDeps) *ExportAuditEventsUsecase {
	return &ExportAuditEventsUsecase{deps: deps}
}

func (u *ExportAuditEventsUsecase) Run(ctx context.Context, input ExportAuditEventsInput) (_ ExportAuditEventsOutput, err error) {
	defer derrors.Wrap(&err, "audit.ExportAuditEventsUsecase.Run")
	f, err := filterOf(input.FilterInput)
	if err != nil {
		return ExportAuditEventsOutput{}, err
	}
	if !input.Actor.IsAdmin() {
		return ExportAuditEventsOutput{}, audit.Deny(ErrNotAllowedExport, actionExport, nil)
	}
	if err := checkPeriod(f); err != nil {
		return ExportAuditEventsOutput{}, err
	}
	entries, err := u.deps.AuditEventRepository.Find(ctx, f, ExportLimit+1)
	if err != nil {
		return ExportAuditEventsOutput{}, err
	}
	if len(entries) > ExportLimit {
		return ExportAuditEventsOutput{}, ErrTooManyToExport
	}
	events, err := withUsers(ctx, u.deps.UserDirectoryPort, entries)
	if err != nil {
		return ExportAuditEventsOutput{}, err
	}
	details := filterDetails(f)
	details["count"] = len(events)
	err = u.deps.AuditLogPort.Record(ctx, audit.Event{
		Actor: audit.UserActor(input.Actor.AccountID()), Action: actionExport, Result: audit.Success, Details: details,
	})
	if err != nil {
		return ExportAuditEventsOutput{}, err
	}
	return ExportAuditEventsOutput{Events: events}, nil
}

// filterDetails keeps the conditions that were given.
func filterDetails(f domain.Filter) map[string]any {
	d := map[string]any{}
	if f.From != nil {
		d["from"] = *f.From
	}
	if f.To != nil {
		d["to"] = *f.To
	}
	if f.ActorType != nil {
		d["actor_type"] = f.ActorType.String()
	}
	if f.Result != nil {
		d["result"] = f.Result.String()
	}
	for k, v := range map[string]string{
		"actor_id": f.ActorID, "action": f.Action, "target_type": f.TargetType, "target_id": f.TargetID,
	} {
		if v != "" {
			d[k] = v
		}
	}
	return d
}
