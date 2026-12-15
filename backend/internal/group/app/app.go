// Package app is the public entry point of the group context's application layer.
package app

import (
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
)

var (
	ErrNotAllowedReadGroup   = usecase.ErrNotAllowedReadGroup
	ErrNotAllowedChangeGroup = usecase.ErrNotAllowedChangeGroup
	ErrNotAllowedDeleteGroup = usecase.ErrNotAllowedDeleteGroup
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

// AuditEventOf turns a group event into its audit log record; the repository writes it in the
// transaction that stores the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
