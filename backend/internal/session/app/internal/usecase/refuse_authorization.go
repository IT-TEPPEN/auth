package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RefuseAuthorizationUsecase closes the request when the person refuses the app on the consent
// screen (POST /api/v3/authorization-requests/{id}/refuse, ADR-026 §5). The browser then resumes
// the request, which tells the app access_denied.
type RefuseAuthorizationUsecase struct{ authorizer }

type RefuseAuthorizationInput struct {
	Actor     principal.Principal
	RequestID string // from the path
}

func NewRefuseAuthorizationUsecase(deps AuthorizationDeps) *RefuseAuthorizationUsecase {
	return &RefuseAuthorizationUsecase{authorizer{deps: deps}}
}

// Run is ErrAuthorizationRequestNotFound unless the request is open.
func (u *RefuseAuthorizationUsecase) Run(ctx context.Context, in RefuseAuthorizationInput) (err error) {
	defer derrors.Wrap(&err, "session.RefuseAuthorizationUsecase.Run")
	r, _, err := u.openRequest(ctx, in.Actor, in.RequestID)
	if err != nil {
		return err
	}
	return u.deps.AuthorizationRequestRepository.Update(ctx, r.ID(), func(_ context.Context, r *domain.AuthorizationRequest) error {
		return r.Refuse(u.now())
	})
}
