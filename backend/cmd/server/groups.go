package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	groupapp "github.com/IT-TEPPEN/auth/internal/group/app"
	grouphttp "github.com/IT-TEPPEN/auth/internal/group/httpapi"
	groupinfra "github.com/IT-TEPPEN/auth/internal/group/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	vaultapp "github.com/IT-TEPPEN/auth/internal/vault/app"
)

type groupsUsecases struct {
	httpUsecases grouphttp.GroupsUsecases
	// for the account context (managedGroups)
	listSolelyManagedGroupsInternalUsecase    *groupapp.ListSolelyManagedGroupsInternalUsecase
	removeAccountFromAllGroupsInternalUsecase *groupapp.RemoveAccountFromAllGroupsInternalUsecase
	// for the vault context (groupRoles)
	findGroupInternalUsecase             *groupapp.FindGroupInternalUsecase
	listGroupsOfMemberInternalUsecase    *groupapp.ListGroupsOfMemberInternalUsecase
	findGroupOfSystemUserInternalUsecase *groupapp.FindGroupOfSystemUserInternalUsecase
}

func newGroupsUsecases(db *database.DB, auditLog audit.Log, accounts groupapp.AccountStatusPort,
	systemUsers groupapp.SystemUserPort, items groupapp.SecretItemsPort) groupsUsecases {
	groups := groupinfra.NewPostgresGroupRepository(db, auditLog)
	return groupsUsecases{
		listSolelyManagedGroupsInternalUsecase: groupapp.NewListSolelyManagedGroupsInternalUsecase(groupapp.ListSolelyManagedGroupsInternalDeps{
			GroupRepository: groups, AccountStatusPort: accounts,
		}),
		removeAccountFromAllGroupsInternalUsecase: groupapp.NewRemoveAccountFromAllGroupsInternalUsecase(groupapp.RemoveAccountFromAllGroupsInternalDeps{GroupRepository: groups}),
		findGroupInternalUsecase:                  groupapp.NewFindGroupInternalUsecase(groupapp.FindGroupInternalDeps{GroupRepository: groups}),
		listGroupsOfMemberInternalUsecase:         groupapp.NewListGroupsOfMemberInternalUsecase(groupapp.ListGroupsOfMemberInternalDeps{GroupRepository: groups}),
		findGroupOfSystemUserInternalUsecase:      groupapp.NewFindGroupOfSystemUserInternalUsecase(groupapp.FindGroupOfSystemUserInternalDeps{GroupRepository: groups}),
		httpUsecases:                              newGroupsHTTPUsecases(groups, accounts, systemUsers, items),
	}
}

func newGroupsHTTPUsecases(groups *groupinfra.PostgresGroupRepository, accounts groupapp.AccountStatusPort,
	systemUsers groupapp.SystemUserPort, items groupapp.SecretItemsPort) grouphttp.GroupsUsecases {
	return grouphttp.GroupsUsecases{
		ListGroupsUsecase:  groupapp.NewListGroupsUsecase(groupapp.ListGroupsDeps{GroupRepository: groups}),
		GetGroupUsecase:    groupapp.NewGetGroupUsecase(groupapp.GetGroupDeps{GroupRepository: groups}),
		CreateGroupUsecase: groupapp.NewCreateGroupUsecase(groupapp.CreateGroupDeps{GroupRepository: groups}),
		ChangeGroupUsecase: groupapp.NewChangeGroupUsecase(groupapp.ChangeGroupDeps{GroupRepository: groups}),
		DeleteGroupUsecase: groupapp.NewDeleteGroupUsecase(groupapp.DeleteGroupDeps{GroupRepository: groups, SecretItemsPort: items}),

		AddMemberUsecase:     groupapp.NewAddMemberUsecase(groupapp.AddMemberDeps{GroupRepository: groups, AccountStatusPort: accounts}),
		RemoveMemberUsecase:  groupapp.NewRemoveMemberUsecase(groupapp.RemoveMemberDeps{GroupRepository: groups, AccountStatusPort: accounts}),
		AddManagerUsecase:    groupapp.NewAddManagerUsecase(groupapp.AddManagerDeps{GroupRepository: groups, AccountStatusPort: accounts}),
		RemoveManagerUsecase: groupapp.NewRemoveManagerUsecase(groupapp.RemoveManagerDeps{GroupRepository: groups, AccountStatusPort: accounts}),

		AddSystemUserUsecase:    groupapp.NewAddSystemUserUsecase(groupapp.AddSystemUserDeps{GroupRepository: groups, SystemUserPort: systemUsers}),
		RemoveSystemUserUsecase: groupapp.NewRemoveSystemUserUsecase(groupapp.RemoveSystemUserDeps{GroupRepository: groups, SystemUserPort: systemUsers}),
	}
}

// managedGroups implements account's ManagedGroupsPort with the group use cases, and the vault ones
// for what the groups own (the flow crosses three contexts: docs/system-overview.md §2). The use cases are set
// after both contexts' use cases exist, because each one uses the other.
type managedGroups struct {
	listSolelyManagedGroupsInternalUsecase    *groupapp.ListSolelyManagedGroupsInternalUsecase
	removeAccountFromAllGroupsInternalUsecase *groupapp.RemoveAccountFromAllGroupsInternalUsecase
	suspendGroupItemsInternalUsecase          *vaultapp.SuspendGroupItemsInternalUsecase
}

func (m *managedGroups) SolelyManaged(ctx context.Context, accountID int64) ([]accountapp.GroupRef, error) {
	output, err := m.listSolelyManagedGroupsInternalUsecase.Run(ctx, groupapp.ListSolelyManagedGroupsInternalInput{AccountID: accountID})
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.GroupRef, len(output.Groups))
	for i, group := range output.Groups {
		refs[i] = accountapp.GroupRef{ID: group.ID().String(), Name: group.Name().String()}
	}
	return refs, nil
}

func (m *managedGroups) RemoveAccount(ctx context.Context, actorID, accountID int64) ([]string, error) {
	output, err := m.removeAccountFromAllGroupsInternalUsecase.Run(ctx, groupapp.RemoveAccountFromAllGroupsInternalInput{ActorID: actorID, AccountID: accountID})
	return output.GroupIDs, err
}

// LeftWithoutManager suspends the groups' secret items (ADR-016 §4).
func (m *managedGroups) LeftWithoutManager(ctx context.Context, actorID int64, groupIDs []string) error {
	_, err := m.suspendGroupItemsInternalUsecase.Run(ctx, vaultapp.SuspendGroupItemsInternalInput{ActorID: actorID, GroupIDs: groupIDs})
	return err
}
