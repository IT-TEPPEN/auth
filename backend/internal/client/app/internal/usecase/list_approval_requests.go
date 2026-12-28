package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ListApprovalRequestsUsecase: an administrator lists the requests they can decide on
// (GET /api/v3/approval-requests, ADR-026 §8).
type ListApprovalRequestsUsecase struct{ deps ListApprovalRequestsDeps }

type ListApprovalRequestsDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ListApprovalRequestsInput struct {
	Actor principal.Principal
}

type ListApprovalRequestsOutput struct {
	Apps []*domain.App // each with its request, the oldest request first
}

func NewListApprovalRequestsUsecase(deps ListApprovalRequestsDeps) *ListApprovalRequestsUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ListApprovalRequestsUsecase{deps: deps}
}

func (u *ListApprovalRequestsUsecase) Run(ctx context.Context, in ListApprovalRequestsInput) (_ ListApprovalRequestsOutput, err error) {
	defer derrors.Wrap(&err, "client.ListApprovalRequestsUsecase.Run")
	if !in.Actor.IsAdmin() {
		return ListApprovalRequestsOutput{}, audit.Deny(ErrNotAllowedReadApprovalRequests, actionReadApprovalRequests, nil)
	}
	apps, err := u.deps.AppRepository.ListRequestingApproval(ctx)
	if err != nil {
		return ListApprovalRequestsOutput{}, err
	}
	now := u.deps.Now()
	apps = slices.DeleteFunc(apps, func(app *domain.App) bool { return !app.ApprovalRequest().AwaitsDecision(now) })
	slices.SortStableFunc(apps, func(a, b *domain.App) int {
		return a.ApprovalRequest().RequestedAt.Compare(b.ApprovalRequest().RequestedAt)
	})
	return ListApprovalRequestsOutput{Apps: apps}, nil
}
