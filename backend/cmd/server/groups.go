package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	groupapp "github.com/IT-TEPPEN/auth/internal/group/app"
	grouphttp "github.com/IT-TEPPEN/auth/internal/group/httpapi"
	groupinfra "github.com/IT-TEPPEN/auth/internal/group/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

type groupsUsecases struct {
	httpUsecases grouphttp.GroupsUsecases
	// for the account context (managedGroups)
	listSolelyManagedGroupsUsecase    *groupapp.ListSolelyManagedGroupsUsecase
	removeAccountFromAllGroupsUsecase *groupapp.RemoveAccountFromAllGroupsUsecase
}

func newGroupsUsecases(db *database.DB, auditLog groupinfra.AuditLogWriter, accounts groupapp.AccountStatusPort,
	systemUsers groupapp.SystemUserPort) groupsUsecases {
	groups := groupinfra.NewPostgresGroupRepository(db, auditLog)
	return groupsUsecases{
		listSolelyManagedGroupsUsecase: groupapp.NewListSolelyManagedGroupsUsecase(groupapp.ListSolelyManagedGroupsDeps{
			GroupRepository: groups, AccountStatusPort: accounts,
		}),
		removeAccountFromAllGroupsUsecase: groupapp.NewRemoveAccountFromAllGroupsUsecase(groupapp.RemoveAccountFromAllGroupsDeps{GroupRepository: groups}),
		httpUsecases:                      newGroupsHTTPUsecases(groups, accounts, systemUsers),
	}
}

func newGroupsHTTPUsecases(groups *groupinfra.PostgresGroupRepository, accounts groupapp.AccountStatusPort,
	systemUsers groupapp.SystemUserPort) grouphttp.GroupsUsecases {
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

// managedGroups implements account's ManagedGroupsPort with the group use cases. The use cases are set
// after both contexts' use cases exist, because each one uses the other.
type managedGroups struct {
	listSolelyManagedGroupsUsecase    *groupapp.ListSolelyManagedGroupsUsecase
	removeAccountFromAllGroupsUsecase *groupapp.RemoveAccountFromAllGroupsUsecase
}

func (m *managedGroups) SolelyManaged(ctx context.Context, accountID int64) ([]accountapp.GroupRef, error) {
	output, err := m.listSolelyManagedGroupsUsecase.Run(ctx, groupapp.ListSolelyManagedGroupsInput{AccountID: accountID})
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.GroupRef, len(output.Groups))
	for i, group := range output.Groups {
		refs[i] = accountapp.GroupRef{ID: group.ID().String(), Name: group.Name().String()}
	}
	return refs, nil
}

// RemoveAccount acts as an admin: only admins delete users.
func (m *managedGroups) RemoveAccount(ctx context.Context, actorID, accountID int64) ([]string, error) {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return nil, err
	}
	output, err := m.removeAccountFromAllGroupsUsecase.Run(ctx, groupapp.RemoveAccountFromAllGroupsInput{Actor: admin, AccountID: accountID})
	if err != nil {
		return nil, err
	}
	return output.GroupIDs, nil
}
