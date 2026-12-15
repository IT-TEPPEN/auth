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
	membership := groupapp.MembershipDeps{GroupRepository: groups, AccountStatusPort: accounts}
	systemUserDeps := groupapp.SystemUsersDeps{GroupRepository: groups, SystemUserPort: systemUsers}
	return grouphttp.GroupsUsecases{
		ListGroupsUsecase:  groupapp.NewListGroupsUsecase(groupapp.ListGroupsDeps{GroupRepository: groups}),
		GetGroupUsecase:    groupapp.NewGetGroupUsecase(groupapp.GetGroupDeps{GroupRepository: groups}),
		CreateGroupUsecase: groupapp.NewCreateGroupUsecase(groupapp.CreateGroupDeps{GroupRepository: groups}),
		ChangeGroupUsecase: groupapp.NewChangeGroupUsecase(groupapp.ChangeGroupDeps{GroupRepository: groups}),
		DeleteGroupUsecase: groupapp.NewDeleteGroupUsecase(groupapp.DeleteGroupDeps{GroupRepository: groups}),

		AddMemberUsecase:     groupapp.NewAddMemberUsecase(membership),
		RemoveMemberUsecase:  groupapp.NewRemoveMemberUsecase(membership),
		AddManagerUsecase:    groupapp.NewAddManagerUsecase(membership),
		RemoveManagerUsecase: groupapp.NewRemoveManagerUsecase(membership),

		AddSystemUserUsecase:    groupapp.NewAddSystemUserUsecase(systemUserDeps),
		RemoveSystemUserUsecase: groupapp.NewRemoveSystemUserUsecase(systemUserDeps),
	}
}
