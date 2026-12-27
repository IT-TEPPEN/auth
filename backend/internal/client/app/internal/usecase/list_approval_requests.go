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
// (GET /api/v3/app-registrations, ADR-026 §8).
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
	Requests []ApprovalRequest // oldest first
}

type ApprovalRequest struct {
	App          *domain.App
	Registration domain.Registration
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
		return ListApprovalRequestsOutput{}, audit.Deny(ErrNotAllowedReadRegistration, actionReadRegistration, nil)
	}
	apps, err := u.deps.AppRepository.ListRequestingApproval(ctx)
	if err != nil {
		return ListApprovalRequestsOutput{}, err
	}
	now := u.deps.Now()
	requests := []ApprovalRequest{}
	for _, app := range apps {
		for _, registration := range app.Registrations() {
			if registration.AwaitsDecision(now) {
				requests = append(requests, ApprovalRequest{App: app, Registration: registration})
			}
		}
	}
	slices.SortStableFunc(requests, func(a, b ApprovalRequest) int {
		return a.Registration.RequestedAt.Compare(b.Registration.RequestedAt)
	})
	return ListApprovalRequestsOutput{Requests: requests}, nil
}
