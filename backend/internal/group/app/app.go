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

	FindGroupInternalUsecase = usecase.FindGroupInternalUsecase
	FindGroupInternalDeps    = usecase.FindGroupInternalDeps
	FindGroupInternalInput   = usecase.FindGroupInternalInput
	FindGroupInternalOutput  = usecase.FindGroupInternalOutput

	ListGroupsOfMemberInternalUsecase = usecase.ListGroupsOfMemberInternalUsecase
	ListGroupsOfMemberInternalDeps    = usecase.ListGroupsOfMemberInternalDeps
	ListGroupsOfMemberInternalInput   = usecase.ListGroupsOfMemberInternalInput
	ListGroupsOfMemberInternalOutput  = usecase.ListGroupsOfMemberInternalOutput

	GetGroupUsecase = usecase.GetGroupUsecase
	GetGroupDeps    = usecase.GetGroupDeps
	GetGroupInput   = usecase.GetGroupInput
	GetGroupOutput  = usecase.GetGroupOutput

	FindGroupOfSystemUserInternalUsecase = usecase.FindGroupOfSystemUserInternalUsecase
	FindGroupOfSystemUserInternalDeps    = usecase.FindGroupOfSystemUserInternalDeps
	FindGroupOfSystemUserInternalInput   = usecase.FindGroupOfSystemUserInternalInput
	FindGroupOfSystemUserInternalOutput  = usecase.FindGroupOfSystemUserInternalOutput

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

	ListSolelyManagedGroupsInternalUsecase = usecase.ListSolelyManagedGroupsInternalUsecase
	ListSolelyManagedGroupsInternalDeps    = usecase.ListSolelyManagedGroupsInternalDeps
	ListSolelyManagedGroupsInternalInput   = usecase.ListSolelyManagedGroupsInternalInput
	ListSolelyManagedGroupsInternalOutput  = usecase.ListSolelyManagedGroupsInternalOutput

	RemoveAccountFromAllGroupsInternalUsecase = usecase.RemoveAccountFromAllGroupsInternalUsecase
	RemoveAccountFromAllGroupsInternalDeps    = usecase.RemoveAccountFromAllGroupsInternalDeps
	RemoveAccountFromAllGroupsInternalInput   = usecase.RemoveAccountFromAllGroupsInternalInput
	RemoveAccountFromAllGroupsInternalOutput  = usecase.RemoveAccountFromAllGroupsInternalOutput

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

func NewFindGroupInternalUsecase(deps FindGroupInternalDeps) *FindGroupInternalUsecase {
	return usecase.NewFindGroupInternalUsecase(deps)
}

func NewListGroupsOfMemberInternalUsecase(deps ListGroupsOfMemberInternalDeps) *ListGroupsOfMemberInternalUsecase {
	return usecase.NewListGroupsOfMemberInternalUsecase(deps)
}

func NewGetGroupUsecase(deps GetGroupDeps) *GetGroupUsecase { return usecase.NewGetGroupUsecase(deps) }

func NewFindGroupOfSystemUserInternalUsecase(deps FindGroupOfSystemUserInternalDeps) *FindGroupOfSystemUserInternalUsecase {
	return usecase.NewFindGroupOfSystemUserInternalUsecase(deps)
}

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

func NewListSolelyManagedGroupsInternalUsecase(deps ListSolelyManagedGroupsInternalDeps) *ListSolelyManagedGroupsInternalUsecase {
	return usecase.NewListSolelyManagedGroupsInternalUsecase(deps)
}

func NewRemoveAccountFromAllGroupsInternalUsecase(deps RemoveAccountFromAllGroupsInternalDeps) *RemoveAccountFromAllGroupsInternalUsecase {
	return usecase.NewRemoveAccountFromAllGroupsInternalUsecase(deps)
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
