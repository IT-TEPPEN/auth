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

	MembershipDeps       = usecase.MembershipDeps
	MembershipInput      = usecase.MembershipInput
	MembershipOutput     = usecase.MembershipOutput
	AddMemberUsecase     = usecase.AddMemberUsecase
	RemoveMemberUsecase  = usecase.RemoveMemberUsecase
	AddManagerUsecase    = usecase.AddManagerUsecase
	RemoveManagerUsecase = usecase.RemoveManagerUsecase
	AccountStatusPort    = port.AccountStatusPort

	SystemUsersDeps         = usecase.SystemUsersDeps
	SystemUsersInput        = usecase.SystemUsersInput
	SystemUsersOutput       = usecase.SystemUsersOutput
	AddSystemUserUsecase    = usecase.AddSystemUserUsecase
	RemoveSystemUserUsecase = usecase.RemoveSystemUserUsecase
	SystemUserPort          = port.SystemUserPort
)

var (
	ErrNotAllowedReadGroup     = usecase.ErrNotAllowedReadGroup
	ErrNotAllowedChangeGroup   = usecase.ErrNotAllowedChangeGroup
	ErrNotAllowedDeleteGroup   = usecase.ErrNotAllowedDeleteGroup
	ErrAccountNotFound         = usecase.ErrAccountNotFound
	ErrNoActiveManagerLeft     = usecase.ErrNoActiveManagerLeft
	ErrNotAllowedAddSystemUser = usecase.ErrNotAllowedAddSystemUser
	ErrSystemUserNotFound      = usecase.ErrSystemUserNotFound
)

func NewCreateGroupUsecase(deps CreateGroupDeps) *CreateGroupUsecase {
	return usecase.NewCreateGroupUsecase(deps)
}

func NewListGroupsUsecase(deps ListGroupsDeps) *ListGroupsUsecase {
	return usecase.NewListGroupsUsecase(deps)
}

func NewGetGroupUsecase(deps GetGroupDeps) *GetGroupUsecase { return usecase.NewGetGroupUsecase(deps) }

func NewChangeGroupUsecase(deps ChangeGroupDeps) *ChangeGroupUsecase {
	return usecase.NewChangeGroupUsecase(deps)
}

func NewDeleteGroupUsecase(deps DeleteGroupDeps) *DeleteGroupUsecase {
	return usecase.NewDeleteGroupUsecase(deps)
}

func NewAddMemberUsecase(deps MembershipDeps) *AddMemberUsecase {
	return usecase.NewAddMemberUsecase(deps)
}

func NewRemoveMemberUsecase(deps MembershipDeps) *RemoveMemberUsecase {
	return usecase.NewRemoveMemberUsecase(deps)
}

func NewAddManagerUsecase(deps MembershipDeps) *AddManagerUsecase {
	return usecase.NewAddManagerUsecase(deps)
}

func NewRemoveManagerUsecase(deps MembershipDeps) *RemoveManagerUsecase {
	return usecase.NewRemoveManagerUsecase(deps)
}

func NewAddSystemUserUsecase(deps SystemUsersDeps) *AddSystemUserUsecase {
	return usecase.NewAddSystemUserUsecase(deps)
}

func NewRemoveSystemUserUsecase(deps SystemUsersDeps) *RemoveSystemUserUsecase {
	return usecase.NewRemoveSystemUserUsecase(deps)
}

// AuditEventOf turns a group event into its audit log record; the repository writes it in the
// transaction that stores the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
