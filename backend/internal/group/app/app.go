// Package app is the public entry point of the group context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type (
	CreateGroupUsecase = usecase.CreateGroupUsecase
	CreateGroupDeps    = usecase.CreateGroupDeps
	CreateGroupInput   = usecase.CreateGroupInput
	CreateGroupOutput  = usecase.CreateGroupOutput

	ListGroupsUsecase = usecase.ListGroupsUsecase
	ListGroupsDeps    = usecase.ListGroupsDeps
	ListGroupsInput   = usecase.ListGroupsInput
	ListGroupsOutput  = usecase.ListGroupsOutput

	FindGroupUsecase = usecase.FindGroupUsecase
	FindGroupDeps    = usecase.FindGroupDeps
	FindGroupInput   = usecase.FindGroupInput
	FindGroupOutput  = usecase.FindGroupOutput

	ListGroupsOfMemberUsecase = usecase.ListGroupsOfMemberUsecase
	ListGroupsOfMemberDeps    = usecase.ListGroupsOfMemberDeps
	ListGroupsOfMemberInput   = usecase.ListGroupsOfMemberInput
	ListGroupsOfMemberOutput  = usecase.ListGroupsOfMemberOutput

	GetGroupUsecase = usecase.GetGroupUsecase
	GetGroupDeps    = usecase.GetGroupDeps
	GetGroupInput   = usecase.GetGroupInput
	GetGroupOutput  = usecase.GetGroupOutput

	ChangeGroupUsecase = usecase.ChangeGroupUsecase
	ChangeGroupDeps    = usecase.ChangeGroupDeps
	ChangeGroupInput   = usecase.ChangeGroupInput
	ChangeGroupOutput  = usecase.ChangeGroupOutput

	DeleteGroupUsecase = usecase.DeleteGroupUsecase
	DeleteGroupDeps    = usecase.DeleteGroupDeps
	DeleteGroupInput   = usecase.DeleteGroupInput

	AddMemberUsecase = usecase.AddMemberUsecase
	AddMemberDeps    = usecase.AddMemberDeps
	AddMemberInput   = usecase.AddMemberInput
	AddMemberOutput  = usecase.AddMemberOutput

	RemoveMemberUsecase = usecase.RemoveMemberUsecase
	RemoveMemberDeps    = usecase.RemoveMemberDeps
	RemoveMemberInput   = usecase.RemoveMemberInput
	RemoveMemberOutput  = usecase.RemoveMemberOutput

	AddManagerUsecase = usecase.AddManagerUsecase
	AddManagerDeps    = usecase.AddManagerDeps
	AddManagerInput   = usecase.AddManagerInput
	AddManagerOutput  = usecase.AddManagerOutput

	RemoveManagerUsecase = usecase.RemoveManagerUsecase
	RemoveManagerDeps    = usecase.RemoveManagerDeps
	RemoveManagerInput   = usecase.RemoveManagerInput
	RemoveManagerOutput  = usecase.RemoveManagerOutput

	ListSolelyManagedGroupsUsecase = usecase.ListSolelyManagedGroupsUsecase
	ListSolelyManagedGroupsDeps    = usecase.ListSolelyManagedGroupsDeps
	ListSolelyManagedGroupsInput   = usecase.ListSolelyManagedGroupsInput
	ListSolelyManagedGroupsOutput  = usecase.ListSolelyManagedGroupsOutput

	RemoveAccountFromAllGroupsUsecase = usecase.RemoveAccountFromAllGroupsUsecase
	RemoveAccountFromAllGroupsDeps    = usecase.RemoveAccountFromAllGroupsDeps
	RemoveAccountFromAllGroupsInput   = usecase.RemoveAccountFromAllGroupsInput
	RemoveAccountFromAllGroupsOutput  = usecase.RemoveAccountFromAllGroupsOutput

	AddSystemUserUsecase = usecase.AddSystemUserUsecase
	AddSystemUserDeps    = usecase.AddSystemUserDeps
	AddSystemUserInput   = usecase.AddSystemUserInput
	AddSystemUserOutput  = usecase.AddSystemUserOutput

	RemoveSystemUserUsecase = usecase.RemoveSystemUserUsecase
	RemoveSystemUserDeps    = usecase.RemoveSystemUserDeps
	RemoveSystemUserInput   = usecase.RemoveSystemUserInput
	RemoveSystemUserOutput  = usecase.RemoveSystemUserOutput

	AccountStatusPort = port.AccountStatusPort

	SystemUserPort = port.SystemUserPort

	SecretItemsPort = port.SecretItemsPort
)

var (
	ErrNotAllowedReadGroup     = usecase.ErrNotAllowedReadGroup
	ErrNotAllowedChangeGroup   = usecase.ErrNotAllowedChangeGroup
	ErrNotAllowedDeleteGroup   = usecase.ErrNotAllowedDeleteGroup
	ErrAccountNotFound         = usecase.ErrAccountNotFound
	ErrNoActiveManagerLeft     = usecase.ErrNoActiveManagerLeft
	ErrNotAllowedAddSystemUser = usecase.ErrNotAllowedAddSystemUser
	ErrSystemUserNotFound      = usecase.ErrSystemUserNotFound
	ErrGroupHasItems           = usecase.ErrGroupHasItems
)

func NewCreateGroupUsecase(deps CreateGroupDeps) *CreateGroupUsecase {
	return usecase.NewCreateGroupUsecase(deps)
}

func NewListGroupsUsecase(deps ListGroupsDeps) *ListGroupsUsecase {
	return usecase.NewListGroupsUsecase(deps)
}

func NewFindGroupUsecase(deps FindGroupDeps) *FindGroupUsecase {
	return usecase.NewFindGroupUsecase(deps)
}

func NewListGroupsOfMemberUsecase(deps ListGroupsOfMemberDeps) *ListGroupsOfMemberUsecase {
	return usecase.NewListGroupsOfMemberUsecase(deps)
}

func NewGetGroupUsecase(deps GetGroupDeps) *GetGroupUsecase { return usecase.NewGetGroupUsecase(deps) }

func NewChangeGroupUsecase(deps ChangeGroupDeps) *ChangeGroupUsecase {
	return usecase.NewChangeGroupUsecase(deps)
}

func NewDeleteGroupUsecase(deps DeleteGroupDeps) *DeleteGroupUsecase {
	return usecase.NewDeleteGroupUsecase(deps)
}

func NewAddMemberUsecase(deps AddMemberDeps) *AddMemberUsecase {
	return usecase.NewAddMemberUsecase(deps)
}

func NewRemoveMemberUsecase(deps RemoveMemberDeps) *RemoveMemberUsecase {
	return usecase.NewRemoveMemberUsecase(deps)
}

func NewListSolelyManagedGroupsUsecase(deps ListSolelyManagedGroupsDeps) *ListSolelyManagedGroupsUsecase {
	return usecase.NewListSolelyManagedGroupsUsecase(deps)
}

func NewRemoveAccountFromAllGroupsUsecase(deps RemoveAccountFromAllGroupsDeps) *RemoveAccountFromAllGroupsUsecase {
	return usecase.NewRemoveAccountFromAllGroupsUsecase(deps)
}

func NewAddManagerUsecase(deps AddManagerDeps) *AddManagerUsecase {
	return usecase.NewAddManagerUsecase(deps)
}

func NewRemoveManagerUsecase(deps RemoveManagerDeps) *RemoveManagerUsecase {
	return usecase.NewRemoveManagerUsecase(deps)
}

func NewAddSystemUserUsecase(deps AddSystemUserDeps) *AddSystemUserUsecase {
	return usecase.NewAddSystemUserUsecase(deps)
}

func NewRemoveSystemUserUsecase(deps RemoveSystemUserDeps) *RemoveSystemUserUsecase {
	return usecase.NewRemoveSystemUserUsecase(deps)
}

// AuditEventOf turns a group event into its audit log record; the repository writes it in the
// transaction that stores the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
