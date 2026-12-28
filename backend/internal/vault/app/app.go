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

	ListItemKindsUsecase = usecase.ListItemKindsUsecase
	ListItemKindsOutput  = usecase.ListItemKindsOutput

	GetItemUsecase = usecase.GetItemUsecase
	GetItemDeps    = usecase.GetItemDeps
	GetItemInput   = usecase.GetItemInput
	GetItemOutput  = usecase.GetItemOutput

	ReplaceSecretUsecase = usecase.ReplaceSecretUsecase
	ReplaceSecretDeps    = usecase.ReplaceSecretDeps
	ReplaceSecretInput   = usecase.ReplaceSecretInput
	ReplaceSecretOutput  = usecase.ReplaceSecretOutput

	ChangeItemUsecase = usecase.ChangeItemUsecase
	ChangeItemDeps    = usecase.ChangeItemDeps
	ChangeItemInput   = usecase.ChangeItemInput
	ChangeItemOutput  = usecase.ChangeItemOutput

	SetItemActiveUsecase = usecase.SetItemActiveUsecase
	SetItemActiveDeps    = usecase.SetItemActiveDeps
	SetItemActiveInput   = usecase.SetItemActiveInput
	SetItemActiveOutput  = usecase.SetItemActiveOutput

	DeleteItemUsecase = usecase.DeleteItemUsecase
	DeleteItemDeps    = usecase.DeleteItemDeps
	DeleteItemInput   = usecase.DeleteItemInput

	ShareItemUsecase = usecase.ShareItemUsecase
	ShareItemDeps    = usecase.ShareItemDeps
	ShareItemInput   = usecase.ShareItemInput
	ShareItemOutput  = usecase.ShareItemOutput

	UnshareItemUsecase = usecase.UnshareItemUsecase
	UnshareItemDeps    = usecase.UnshareItemDeps
	UnshareItemInput   = usecase.UnshareItemInput
	UnshareItemOutput  = usecase.UnshareItemOutput

	HasGroupItemsInternalUsecase = usecase.HasGroupItemsInternalUsecase
	HasGroupItemsInternalDeps    = usecase.HasGroupItemsInternalDeps
	HasGroupItemsInternalInput   = usecase.HasGroupItemsInternalInput
	HasGroupItemsInternalOutput  = usecase.HasGroupItemsInternalOutput

	SuspendGroupItemsInternalUsecase = usecase.SuspendGroupItemsInternalUsecase
	SuspendGroupItemsInternalDeps    = usecase.SuspendGroupItemsInternalDeps
	SuspendGroupItemsInternalInput   = usecase.SuspendGroupItemsInternalInput
	SuspendGroupItemsInternalOutput  = usecase.SuspendGroupItemsInternalOutput

	GroupPort         = port.GroupPort
	GroupRole         = port.GroupRole
	SSHKeyCheckerPort = port.SSHKeyCheckerPort
	ExpiryNoticePort  = port.ExpiryNoticePort
	ExpiryAlertPort   = port.ExpiryAlertPort
	DailyJobPort      = port.DailyJobPort

	AuditLogPort = port.AuditLogPort

	TakeOutItemUsecase = usecase.TakeOutItemUsecase
	TakeOutItemDeps    = usecase.TakeOutItemDeps
	TakeOutItemInput   = usecase.TakeOutItemInput
	TakeOutItemOutput  = usecase.TakeOutItemOutput

	TakeOutMatchingItemUsecase = usecase.TakeOutMatchingItemUsecase
	TakeOutMatchingItemDeps    = usecase.TakeOutMatchingItemDeps
	TakeOutMatchingItemInput   = usecase.TakeOutMatchingItemInput
	TakeOutMatchingItemOutput  = usecase.TakeOutMatchingItemOutput

	AlertExpiringItemsInternalUsecase = usecase.AlertExpiringItemsInternalUsecase
	AlertExpiringItemsInternalDeps    = usecase.AlertExpiringItemsInternalDeps

	GetExpiryNoticeUsecase = usecase.GetExpiryNoticeUsecase
	GetExpiryNoticeDeps    = usecase.GetExpiryNoticeDeps
	GetExpiryNoticeOutput  = usecase.GetExpiryNoticeOutput
)

const (
	NotInGroup = port.NotInGroup
	Member     = port.Member
	Manager    = port.Manager
)

var (
	ErrNotSSHKey         = port.ErrNotSSHKey
	ErrPassphraseMissing = port.ErrPassphraseMissing
	ErrWrongPassphrase   = port.ErrWrongPassphrase

	ErrGroupNotFound              = usecase.ErrGroupNotFound
	ErrNotAllowedRegisterItem     = usecase.ErrNotAllowedRegisterItem
	ErrNotAllowedReadItem         = usecase.ErrNotAllowedReadItem
	ErrNotAllowedReplaceSecret    = usecase.ErrNotAllowedReplaceSecret
	ErrNotAllowedChangeItem       = usecase.ErrNotAllowedChangeItem
	ErrNotAllowedShareItem        = usecase.ErrNotAllowedShareItem
	ErrNotAllowedTakeOut          = usecase.ErrNotAllowedTakeOut
	ErrNotAllowedTakeOutSuspended = usecase.ErrNotAllowedTakeOutSuspended
	ErrNotAllowedUnshareItem      = usecase.ErrNotAllowedUnshareItem
)

func NewRegisterItemUsecase(deps RegisterItemDeps) *RegisterItemUsecase {
	return usecase.NewRegisterItemUsecase(deps)
}

func NewListItemsUsecase(deps ListItemsDeps) *ListItemsUsecase {
	return usecase.NewListItemsUsecase(deps)
}

func NewTakeOutItemUsecase(deps TakeOutItemDeps) *TakeOutItemUsecase {
	return usecase.NewTakeOutItemUsecase(deps)
}

func NewTakeOutMatchingItemUsecase(deps TakeOutMatchingItemDeps) *TakeOutMatchingItemUsecase {
	return usecase.NewTakeOutMatchingItemUsecase(deps)
}

func NewAlertExpiringItemsInternalUsecase(deps AlertExpiringItemsInternalDeps) *AlertExpiringItemsInternalUsecase {
	return usecase.NewAlertExpiringItemsInternalUsecase(deps)
}

func NewGetExpiryNoticeUsecase(deps GetExpiryNoticeDeps) *GetExpiryNoticeUsecase {
	return usecase.NewGetExpiryNoticeUsecase(deps)
}

func NewListItemKindsUsecase() *ListItemKindsUsecase { return usecase.NewListItemKindsUsecase() }

func NewGetItemUsecase(deps GetItemDeps) *GetItemUsecase { return usecase.NewGetItemUsecase(deps) }

func NewReplaceSecretUsecase(deps ReplaceSecretDeps) *ReplaceSecretUsecase {
	return usecase.NewReplaceSecretUsecase(deps)
}

func NewChangeItemUsecase(deps ChangeItemDeps) *ChangeItemUsecase {
	return usecase.NewChangeItemUsecase(deps)
}

func NewSetItemActiveUsecase(deps SetItemActiveDeps) *SetItemActiveUsecase {
	return usecase.NewSetItemActiveUsecase(deps)
}

func NewDeleteItemUsecase(deps DeleteItemDeps) *DeleteItemUsecase {
	return usecase.NewDeleteItemUsecase(deps)
}

func NewHasGroupItemsInternalUsecase(deps HasGroupItemsInternalDeps) *HasGroupItemsInternalUsecase {
	return usecase.NewHasGroupItemsInternalUsecase(deps)
}

func NewSuspendGroupItemsInternalUsecase(deps SuspendGroupItemsInternalDeps) *SuspendGroupItemsInternalUsecase {
	return usecase.NewSuspendGroupItemsInternalUsecase(deps)
}

// AuditEventOf turns an item event into its audit log record; the repository writes it in the
// transaction that stores the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }

func NewShareItemUsecase(deps ShareItemDeps) *ShareItemUsecase {
	return usecase.NewShareItemUsecase(deps)
}

func NewUnshareItemUsecase(deps UnshareItemDeps) *UnshareItemUsecase {
	return usecase.NewUnshareItemUsecase(deps)
}
