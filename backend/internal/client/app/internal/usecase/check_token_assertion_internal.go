package usecase

import (
	"context"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckTokenAssertionInternalUsecase: another context learns which approved app signed an assertion to ask
// for a token, and for whom (ADR-026 §8): the session context, before it issues one.
type CheckTokenAssertionInternalUsecase struct {
	deps CheckTokenAssertionInternalDeps
}

type CheckTokenAssertionInternalDeps struct {
	AppRepository      domain.AppRepository
	TokenAssertionPort port.TokenAssertionPort
}

type CheckTokenAssertionInternalInput struct {
	Assertion string
}

type CheckTokenAssertionInternalOutput struct {
	App     *domain.App
	Subject string // as the app wrote it
}

func NewCheckTokenAssertionInternalUsecase(deps CheckTokenAssertionInternalDeps) *CheckTokenAssertionInternalUsecase {
	return &CheckTokenAssertionInternalUsecase{deps: deps}
}

// Run returns ErrInvalidClientAssertion also for an app that is unknown or not approved: it has no
// key to check the assertion with.
func (u *CheckTokenAssertionInternalUsecase) Run(ctx context.Context, in CheckTokenAssertionInternalInput) (_ CheckTokenAssertionInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.CheckTokenAssertionInternalUsecase.Run")
	id, err := u.deps.TokenAssertionPort.UncheckedAppOf(ctx, in.Assertion)
	if err != nil {
		return CheckTokenAssertionInternalOutput{}, err
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil {
		return CheckTokenAssertionInternalOutput{}, err
	}
	if app == nil || app.Approval() == nil {
		return CheckTokenAssertionInternalOutput{}, fmt.Errorf("%w: %s is not an approved app", ErrInvalidClientAssertion, id)
	}
	subject, err := u.deps.TokenAssertionPort.SubjectOf(ctx, in.Assertion, id, app.Approval().Key)
	if err != nil {
		return CheckTokenAssertionInternalOutput{}, err
	}
	return CheckTokenAssertionInternalOutput{App: app, Subject: subject}, nil
}
