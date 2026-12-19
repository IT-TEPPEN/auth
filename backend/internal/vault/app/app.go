// Package app is the public entry point of the vault context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

type (
	RegisterItemUsecase = usecase.RegisterItemUsecase
	RegisterItemDeps    = usecase.RegisterItemDeps
	RegisterItemInput   = usecase.RegisterItemInput
	RegisterItemOutput  = usecase.RegisterItemOutput

	ListItemsUsecase = usecase.ListItemsUsecase
	ListItemsDeps    = usecase.ListItemsDeps
	ListItemsInput   = usecase.ListItemsInput
	ListItemsOutput  = usecase.ListItemsOutput

	GetItemUsecase = usecase.GetItemUsecase
	GetItemDeps    = usecase.GetItemDeps
	GetItemInput   = usecase.GetItemInput
	GetItemOutput  = usecase.GetItemOutput

	GroupPort = port.GroupPort
	GroupRole = port.GroupRole
)

const (
	NotInGroup = port.NotInGroup
	Member     = port.Member
	Manager    = port.Manager
)

var (
	ErrGroupNotFound          = usecase.ErrGroupNotFound
	ErrNotAllowedRegisterItem = usecase.ErrNotAllowedRegisterItem
	ErrNotAllowedReadItem     = usecase.ErrNotAllowedReadItem
)

func NewRegisterItemUsecase(deps RegisterItemDeps) *RegisterItemUsecase {
	return usecase.NewRegisterItemUsecase(deps)
}

func NewListItemsUsecase(deps ListItemsDeps) *ListItemsUsecase {
	return usecase.NewListItemsUsecase(deps)
}

func NewGetItemUsecase(deps GetItemDeps) *GetItemUsecase { return usecase.NewGetItemUsecase(deps) }

// AuditEventOf turns an item event into its audit log record; the repository writes it in the
// transaction that stores the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
