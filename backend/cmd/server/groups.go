package main

import (
	groupapp "github.com/IT-TEPPEN/auth/internal/group/app"
	grouphttp "github.com/IT-TEPPEN/auth/internal/group/httpapi"
	groupinfra "github.com/IT-TEPPEN/auth/internal/group/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

func newGroupsUsecases(db *database.DB, auditLog groupinfra.AuditLogWriter, accounts groupapp.AccountStatusPort,
	systemUsers groupapp.SystemUserPort) grouphttp.GroupsUsecases {
	groups := groupinfra.NewPostgresGroupRepository(db, auditLog)
	return grouphttp.GroupsUsecases{
		ListGroupsUsecase:  groupapp.NewListGroupsUsecase(groupapp.ListGroupsDeps{GroupRepository: groups}),
		GetGroupUsecase:    groupapp.NewGetGroupUsecase(groupapp.GetGroupDeps{GroupRepository: groups}),
		CreateGroupUsecase: groupapp.NewCreateGroupUsecase(groupapp.CreateGroupDeps{GroupRepository: groups}),
		ChangeGroupUsecase: groupapp.NewChangeGroupUsecase(groupapp.ChangeGroupDeps{GroupRepository: groups}),
		DeleteGroupUsecase: groupapp.NewDeleteGroupUsecase(groupapp.DeleteGroupDeps{GroupRepository: groups}),

		AddMemberUsecase:     groupapp.NewAddMemberUsecase(groupapp.AddMemberDeps{GroupRepository: groups, AccountStatusPort: accounts}),
		RemoveMemberUsecase:  groupapp.NewRemoveMemberUsecase(groupapp.RemoveMemberDeps{GroupRepository: groups, AccountStatusPort: accounts}),
		AddManagerUsecase:    groupapp.NewAddManagerUsecase(groupapp.AddManagerDeps{GroupRepository: groups, AccountStatusPort: accounts}),
		RemoveManagerUsecase: groupapp.NewRemoveManagerUsecase(groupapp.RemoveManagerDeps{GroupRepository: groups, AccountStatusPort: accounts}),

		AddSystemUserUsecase:    groupapp.NewAddSystemUserUsecase(groupapp.AddSystemUserDeps{GroupRepository: groups, SystemUserPort: systemUsers}),
		RemoveSystemUserUsecase: groupapp.NewRemoveSystemUserUsecase(groupapp.RemoveSystemUserDeps{GroupRepository: groups, SystemUserPort: systemUsers}),
	}
}
