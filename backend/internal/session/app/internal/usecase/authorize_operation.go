package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AuthorizeOperationUsecase refuses an operation whose scope the access token lacks.
type AuthorizeOperationUsecase struct{}

type AuthorizeOperationInput struct {
	Operation Operation
	// Scopes are those of the access token.
	Scopes domain.ScopeSet
}

func NewAuthorizeOperationUsecase() *AuthorizeOperationUsecase { return &AuthorizeOperationUsecase{} }

func (u *AuthorizeOperationUsecase) Run(_ context.Context, input AuthorizeOperationInput) (err error) {
	defer derrors.Wrap(&err, "session.AuthorizeOperationUsecase.Run")
	required, err := domain.NewScope(input.Operation.Scope())
	if err != nil {
		return err
	}
	if !input.Scopes.Contains(required) {
		return audit.DenyWith(ErrNotAllowedOperation, input.Operation.action, nil, map[string]any{"scope": input.Scopes.String()})
	}
	return nil
}
