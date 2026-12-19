package main

import (
	"context"
	"errors"

	groupapp "github.com/IT-TEPPEN/auth/internal/group/app"
	groupdomain "github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	vaultapp "github.com/IT-TEPPEN/auth/internal/vault/app"
	vaulthttp "github.com/IT-TEPPEN/auth/internal/vault/httpapi"
	vaultinfra "github.com/IT-TEPPEN/auth/internal/vault/infra"
)

func newItemsUsecases(db *database.DB, envelope *kms.Envelope, auditLog vaultinfra.AuditLogWriter, groups vaultapp.GroupPort) vaulthttp.ItemsUsecases {
	items := vaultinfra.NewPostgresItemRepository(db, envelope, auditLog)
	return vaulthttp.ItemsUsecases{
		ListItemsUsecase:    vaultapp.NewListItemsUsecase(vaultapp.ListItemsDeps{ItemRepository: items, GroupPort: groups}),
		GetItemUsecase:      vaultapp.NewGetItemUsecase(vaultapp.GetItemDeps{ItemRepository: items, GroupPort: groups}),
		RegisterItemUsecase: vaultapp.NewRegisterItemUsecase(vaultapp.RegisterItemDeps{ItemRepository: items, GroupPort: groups}),

		ReplaceSecretUsecase: vaultapp.NewReplaceSecretUsecase(vaultapp.ReplaceSecretDeps{ItemRepository: items, GroupPort: groups}),
		ChangeItemUsecase:    vaultapp.NewChangeItemUsecase(vaultapp.ChangeItemDeps{ItemRepository: items, GroupPort: groups}),
		SetItemActiveUsecase: vaultapp.NewSetItemActiveUsecase(vaultapp.SetItemActiveDeps{ItemRepository: items, GroupPort: groups}),
		DeleteItemUsecase:    vaultapp.NewDeleteItemUsecase(vaultapp.DeleteItemDeps{ItemRepository: items, GroupPort: groups}),
	}
}

// groupRoles implements vault's GroupPort with the group use cases.
type groupRoles struct {
	getGroupUsecase   *groupapp.GetGroupUsecase
	listGroupsUsecase *groupapp.ListGroupsUsecase
}

// RoleOf reads the group as an admin: the question is about the account, not asked by it, so no
// refusal is recorded.
func (g groupRoles) RoleOf(ctx context.Context, groupID string, accountID int64) (vaultapp.GroupRole, bool, error) {
	admin, err := principal.User(accountID, true)
	if err != nil {
		return vaultapp.NotInGroup, false, err
	}
	output, err := g.getGroupUsecase.Run(ctx, groupapp.GetGroupInput{Actor: admin, GroupID: groupID})
	if errors.Is(err, groupdomain.ErrGroupNotFound) {
		return vaultapp.NotInGroup, false, nil
	}
	if err != nil {
		return vaultapp.NotInGroup, false, err
	}
	account, err := groupdomain.NewAccountID(accountID)
	switch {
	case err != nil:
		return vaultapp.NotInGroup, false, err
	case output.Group.IsManager(account):
		return vaultapp.Manager, true, nil
	case output.Group.HasMember(account):
		return vaultapp.Member, true, nil
	}
	return vaultapp.NotInGroup, true, nil
}

func (g groupRoles) GroupsOf(ctx context.Context, accountID int64) ([]string, error) {
	person, err := principal.User(accountID, false)
	if err != nil {
		return nil, err
	}
	output, err := g.listGroupsUsecase.Run(ctx, groupapp.ListGroupsInput{Actor: person})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(output.Groups))
	for i, group := range output.Groups {
		ids[i] = group.ID().String()
	}
	return ids, nil
}
