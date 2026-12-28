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

type vaultUsecases struct {
	httpUsecases vaulthttp.ItemsUsecases
	// for the group context (secretItems) and, through it, the account context (managedGroups)
	hasGroupItemsUsecase     *vaultapp.HasGroupItemsUsecase
	suspendGroupItemsUsecase *vaultapp.SuspendGroupItemsUsecase
	// run by every server, while SECRETS_ENABLED is on
	alertExpiringItemsUsecase *vaultapp.AlertExpiringItemsUsecase
}

// newVaultUsecases: envelope is nil while SECRETS_ENABLED is off; the HTTP use cases, which seal and
// open, are then not served.
func newVaultUsecases(db *database.DB, envelope *kms.Envelope, auditLog vaultinfra.AuditLogWriter, groups vaultapp.GroupPort) vaultUsecases {
	items := vaultinfra.NewPostgresItemRepository(db, envelope, auditLog)
	return vaultUsecases{
		hasGroupItemsUsecase:     vaultapp.NewHasGroupItemsUsecase(vaultapp.HasGroupItemsDeps{ItemRepository: items}),
		suspendGroupItemsUsecase: vaultapp.NewSuspendGroupItemsUsecase(vaultapp.SuspendGroupItemsDeps{ItemRepository: items}),
		httpUsecases:             newItemsHTTPUsecases(items, groups, auditLog),
		alertExpiringItemsUsecase: vaultapp.NewAlertExpiringItemsUsecase(vaultapp.AlertExpiringItemsDeps{
			ItemRepository: items, ExpiryNoticePort: vaultinfra.NewFixedExpiryNotice(), ExpiryAlertPort: vaultinfra.NewLogExpiryAlert(),
			DailyJobPort: vaultinfra.NewPostgresDailyJobs(db),
		}),
	}
}

func newItemsHTTPUsecases(items *vaultinfra.PostgresItemRepository, groups vaultapp.GroupPort, auditLog vaultapp.AuditLogPort) vaulthttp.ItemsUsecases {
	sshKeys := vaultinfra.NewCryptoSSHKeyChecker()
	return vaulthttp.ItemsUsecases{
		ListItemsUsecase:       vaultapp.NewListItemsUsecase(vaultapp.ListItemsDeps{ItemRepository: items, GroupPort: groups}),
		ListItemKindsUsecase:   vaultapp.NewListItemKindsUsecase(),
		GetExpiryNoticeUsecase: vaultapp.NewGetExpiryNoticeUsecase(vaultapp.GetExpiryNoticeDeps{ExpiryNoticePort: vaultinfra.NewFixedExpiryNotice()}),
		GetItemUsecase:         vaultapp.NewGetItemUsecase(vaultapp.GetItemDeps{ItemRepository: items, GroupPort: groups}),
		RegisterItemUsecase:    vaultapp.NewRegisterItemUsecase(vaultapp.RegisterItemDeps{ItemRepository: items, GroupPort: groups, SSHKeyCheckerPort: sshKeys}),

		ReplaceSecretUsecase: vaultapp.NewReplaceSecretUsecase(vaultapp.ReplaceSecretDeps{ItemRepository: items, GroupPort: groups, SSHKeyCheckerPort: sshKeys}),
		ChangeItemUsecase:    vaultapp.NewChangeItemUsecase(vaultapp.ChangeItemDeps{ItemRepository: items, GroupPort: groups}),
		SetItemActiveUsecase: vaultapp.NewSetItemActiveUsecase(vaultapp.SetItemActiveDeps{ItemRepository: items, GroupPort: groups}),
		DeleteItemUsecase:    vaultapp.NewDeleteItemUsecase(vaultapp.DeleteItemDeps{ItemRepository: items, GroupPort: groups}),
		ShareItemUsecase:     vaultapp.NewShareItemUsecase(vaultapp.ShareItemDeps{ItemRepository: items, GroupPort: groups}),
		UnshareItemUsecase:   vaultapp.NewUnshareItemUsecase(vaultapp.UnshareItemDeps{ItemRepository: items, GroupPort: groups}),
		TakeOutItemUsecase:   vaultapp.NewTakeOutItemUsecase(vaultapp.TakeOutItemDeps{ItemRepository: items, GroupPort: groups, AuditLogPort: auditLog}),
	}
}

// groupRoles implements vault's GroupPort with the group use cases.
type groupRoles struct {
	getGroupUsecase              *groupapp.GetGroupUsecase
	listGroupsUsecase            *groupapp.ListGroupsUsecase
	findGroupOfSystemUserUsecase *groupapp.FindGroupOfSystemUserUsecase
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

func (g groupRoles) GroupOfSystemUser(ctx context.Context, systemUserID string) (string, bool, error) {
	output, err := g.findGroupOfSystemUserUsecase.Run(ctx, groupapp.FindGroupOfSystemUserInput{SystemUserID: systemUserID})
	if err != nil || output.Group == nil {
		return "", false, err
	}
	return output.Group.ID().String(), true, nil
}

// secretItems implements group's SecretItemsPort with the vault use cases. The use case is set after
// both contexts' use cases exist, because each one uses the other.
type secretItems struct {
	hasGroupItemsUsecase *vaultapp.HasGroupItemsUsecase
}

func (s *secretItems) HasItems(ctx context.Context, groupID string) (bool, error) {
	output, err := s.hasGroupItemsUsecase.Run(ctx, vaultapp.HasGroupItemsInput{GroupID: groupID})
	return output.HasItems, err
}
