package usecase

import (
	"context"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckTokenAssertionUsecase: another context learns which approved app signed an assertion to ask
// for a token, and for whom (ADR-026 §8): the session context, before it issues one.
type CheckTokenAssertionUsecase struct{ deps CheckTokenAssertionDeps }

type CheckTokenAssertionDeps struct {
	AppRepository      domain.AppRepository
	TokenAssertionPort port.TokenAssertionPort
}

type CheckTokenAssertionInput struct {
	Assertion string
}

type CheckTokenAssertionOutput struct {
	App     *domain.App
	Subject string // as the app wrote it
}

func NewCheckTokenAssertionUsecase(deps CheckTokenAssertionDeps) *CheckTokenAssertionUsecase {
	return &CheckTokenAssertionUsecase{deps: deps}
}

// Run returns ErrInvalidClientAssertion also for an app that is unknown or not approved: it has no
// key to check the assertion with.
func (u *CheckTokenAssertionUsecase) Run(ctx context.Context, in CheckTokenAssertionInput) (_ CheckTokenAssertionOutput, err error) {
	defer derrors.Wrap(&err, "client.CheckTokenAssertionUsecase.Run")
	id, err := u.deps.TokenAssertionPort.UncheckedAppOf(ctx, in.Assertion)
	if err != nil {
		return CheckTokenAssertionOutput{}, err
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil {
		return CheckTokenAssertionOutput{}, err
	}
	if app == nil || app.Approval() == nil {
		return CheckTokenAssertionOutput{}, fmt.Errorf("%w: %s is not an approved app", ErrInvalidClientAssertion, id)
	}
	subject, err := u.deps.TokenAssertionPort.SubjectOf(ctx, in.Assertion, id, app.Approval().Key)
	if err != nil {
		return CheckTokenAssertionOutput{}, err
	}
	return CheckTokenAssertionOutput{App: app, Subject: subject}, nil
}
