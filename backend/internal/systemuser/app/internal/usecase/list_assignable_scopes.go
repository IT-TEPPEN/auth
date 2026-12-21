package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ListAssignableScopesUsecase: whoever may read a system user reads the scopes its managers may give
// it now, which are those its app may use for system users (GET /api/v3/system-users/{id}/assignable-scopes).
// They are read through the system user, as its managers may not read the app's grants.
type ListAssignableScopesUsecase struct{ deps ListAssignableScopesDeps }

type ListAssignableScopesDeps struct {
	SystemUserRepository domain.SystemUserRepository
	AppPort              port.AppPort
	APIPort              port.APIPort
}

type ListAssignableScopesInput struct {
	Actor        principal.Principal
	SystemUserID string
}

type ListAssignableScopesOutput struct {
	Scopes []port.APIScope
}

func NewListAssignableScopesUsecase(deps ListAssignableScopesDeps) *ListAssignableScopesUsecase {
	return &ListAssignableScopesUsecase{deps: deps}
}

func (u *ListAssignableScopesUsecase) Run(ctx context.Context, input ListAssignableScopesInput) (_ ListAssignableScopesOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ListAssignableScopesUsecase.Run")
	systemUser, err := readable(ctx, u.deps.SystemUserRepository, u.deps.AppPort, input.Actor, input.SystemUserID)
	if err != nil {
		return ListAssignableScopesOutput{}, err
	}
	if systemUser.IsDeleted() {
		return ListAssignableScopesOutput{}, ErrNotFound
	}
	scopes, err := u.deps.APIPort.ScopesForSystemUsers(ctx, systemUser.App().String())
	if err != nil {
		return ListAssignableScopesOutput{}, err
	}
	return ListAssignableScopesOutput{Scopes: scopes}, nil
}

// toScopes skips a scope the client context gave without an API or a name, which it does not give.
func toScopes(scopes []port.APIScope) []domain.Scope {
	out := make([]domain.Scope, 0, len(scopes))
	for _, scope := range scopes {
		if s, err := domain.NewScope(scope.APIID, scope.Scope); err == nil {
			out = append(out, s)
		}
	}
	return out
}
