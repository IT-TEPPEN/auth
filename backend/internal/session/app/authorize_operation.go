package app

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
	// Scope is the scope claim of the access token.
	Scope string
}

func NewAuthorizeOperationUsecase() *AuthorizeOperationUsecase { return &AuthorizeOperationUsecase{} }

func (u *AuthorizeOperationUsecase) Run(_ context.Context, input AuthorizeOperationInput) (err error) {
	defer derrors.Wrap(&err, "session.AuthorizeOperationUsecase.Run")
	required, err := domain.NewScope(input.Operation.Scope())
	if err != nil {
		return err
	}
	granted, err := domain.ParseScopeSet(input.Scope)
	if err != nil {
		return err
	}
	if !granted.Contains(required) {
		return audit.DenyWith(ErrNotAllowedOperation, input.Operation.action, nil, map[string]any{"scope": granted.String()})
	}
	return nil
}
