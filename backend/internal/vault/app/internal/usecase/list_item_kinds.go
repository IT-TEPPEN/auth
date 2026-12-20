package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ListItemKindsUsecase: anyone signed in reads the kinds of items, with the fields each requires
// (GET /api/v3/secret-kinds, ADR-016 §2). Kinds are defined in code, so nothing can fail.
type ListItemKindsUsecase struct{}

type ListItemKindsOutput struct {
	Kinds []domain.ItemKind // in the order they are offered
}

func NewListItemKindsUsecase() *ListItemKindsUsecase { return &ListItemKindsUsecase{} }

func (u *ListItemKindsUsecase) Run() ListItemKindsOutput {
	return ListItemKindsOutput{Kinds: domain.ItemKinds()}
}
