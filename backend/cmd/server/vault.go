package main

import (
	"context"

	groupapp "github.com/IT-TEPPEN/auth/internal/group/app"
	groupdomain "github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	vaultapp "github.com/IT-TEPPEN/auth/internal/vault/app"
	vaulthttp "github.com/IT-TEPPEN/auth/internal/vault/httpapi"
	vaultinfra "github.com/IT-TEPPEN/auth/internal/vault/infra"
)

// vaultInternalUsecases are the vault use cases that the HTTP API does not run.
type vaultInternalUsecases struct {
	// for the group context (secretItems) and, through it, the account context (managedGroups)
	hasGroupItemsInternalUsecase     *vaultapp.HasGroupItemsInternalUsecase
	suspendGroupItemsInternalUsecase *vaultapp.SuspendGroupItemsInternalUsecase
	// run by every server, while SECRETS_ENABLED is on
	alertExpiringItemsInternalUsecase *vaultapp.AlertExpiringItemsInternalUsecase
	rotateDueItemsInternalUsecase     *vaultapp.RotateDueItemsInternalUsecase
}

func newVaultInternalUsecases(db *database.DB, items *vaultinfra.PostgresItemRepository, postgresPasswords vaultapp.PostgresPasswordPort,
	auditLog vaultapp.AuditLogPort) vaultInternalUsecases {
	return vaultInternalUsecases{
		hasGroupItemsInternalUsecase:     vaultapp.NewHasGroupItemsInternalUsecase(vaultapp.HasGroupItemsInternalDeps{ItemRepository: items}),
		suspendGroupItemsInternalUsecase: vaultapp.NewSuspendGroupItemsInternalUsecase(vaultapp.SuspendGroupItemsInternalDeps{ItemRepository: items}),
		alertExpiringItemsInternalUsecase: vaultapp.NewAlertExpiringItemsInternalUsecase(vaultapp.AlertExpiringItemsInternalDeps{
			ItemRepository: items, ExpiryNoticePort: vaultinfra.NewFixedExpiryNotice(), ExpiryAlertPort: vaultinfra.NewLogExpiryAlert(),
			DailyJobPort: vaultinfra.NewPostgresDailyJobs(db),
		}),
		rotateDueItemsInternalUsecase: vaultapp.NewRotateDueItemsInternalUsecase(vaultapp.RotateDueItemsInternalDeps{
			ItemRepository: items, PostgresPasswordPort: postgresPasswords, AuditLogPort: auditLog,
			RotationAlertPort: vaultinfra.NewLogRotationAlert(), DailyJobPort: vaultinfra.NewPostgresDailyJobs(db),
		}),
	}
}

func newItemsHTTPUsecases(items *vaultinfra.PostgresItemRepository, groups vaultapp.GroupPort, auditLog vaultapp.AuditLogPort,
	postgresPasswords vaultapp.PostgresPasswordPort) vaulthttp.ItemsUsecases {
	sshKeys := vaultinfra.NewCryptoSSHKeyChecker()
	return vaulthttp.ItemsUsecases{
		ListItemsUsecase:       vaultapp.NewListItemsUsecase(vaultapp.ListItemsDeps{ItemRepository: items, GroupPort: groups}),
		ListItemKindsUsecase:   vaultapp.NewListItemKindsUsecase(),
		GetExpiryNoticeUsecase: vaultapp.NewGetExpiryNoticeUsecase(vaultapp.GetExpiryNoticeDeps{ExpiryNoticePort: vaultinfra.NewFixedExpiryNotice()}),
		GetItemUsecase:         vaultapp.NewGetItemUsecase(vaultapp.GetItemDeps{ItemRepository: items, GroupPort: groups}),
		RegisterItemUsecase:    vaultapp.NewRegisterItemUsecase(vaultapp.RegisterItemDeps{ItemRepository: items, GroupPort: groups, SSHKeyCheckerPort: sshKeys}),

		ReplaceSecretUsecase: vaultapp.NewReplaceSecretUsecase(vaultapp.ReplaceSecretDeps{ItemRepository: items, GroupPort: groups, SSHKeyCheckerPort: sshKeys}),
		RotateSecretUsecase: vaultapp.NewRotateSecretUsecase(vaultapp.RotateSecretDeps{
			ItemRepository: items, GroupPort: groups, PostgresPasswordPort: postgresPasswords, AuditLogPort: auditLog,
		}),
		ChangeItemUsecase:             vaultapp.NewChangeItemUsecase(vaultapp.ChangeItemDeps{ItemRepository: items, GroupPort: groups}),
		ChangeRotationIntervalUsecase: vaultapp.NewChangeRotationIntervalUsecase(vaultapp.ChangeRotationIntervalDeps{ItemRepository: items, GroupPort: groups}),
		SetItemActiveUsecase:          vaultapp.NewSetItemActiveUsecase(vaultapp.SetItemActiveDeps{ItemRepository: items, GroupPort: groups}),
		DeleteItemUsecase:             vaultapp.NewDeleteItemUsecase(vaultapp.DeleteItemDeps{ItemRepository: items, GroupPort: groups}),
		ShareItemUsecase:              vaultapp.NewShareItemUsecase(vaultapp.ShareItemDeps{ItemRepository: items, GroupPort: groups}),
		UnshareItemUsecase:            vaultapp.NewUnshareItemUsecase(vaultapp.UnshareItemDeps{ItemRepository: items, GroupPort: groups}),
		TakeOutItemUsecase:            vaultapp.NewTakeOutItemUsecase(vaultapp.TakeOutItemDeps{ItemRepository: items, GroupPort: groups, AuditLogPort: auditLog}),
		TakeOutMatchingItemUsecase: vaultapp.NewTakeOutMatchingItemUsecase(vaultapp.TakeOutMatchingItemDeps{
			ItemRepository: items, GroupPort: groups, AuditLogPort: auditLog,
		}),
	}
}

// groupRoles implements vault's GroupPort with the group use cases.
type groupRoles struct {
	findGroupInternalUsecase             *groupapp.FindGroupInternalUsecase
	listGroupsOfMemberInternalUsecase    *groupapp.ListGroupsOfMemberInternalUsecase
	findGroupOfSystemUserInternalUsecase *groupapp.FindGroupOfSystemUserInternalUsecase
}

func (g groupRoles) RoleOf(ctx context.Context, groupID string, accountID int64) (vaultapp.GroupRole, bool, error) {
	output, err := g.findGroupInternalUsecase.Run(ctx, groupapp.FindGroupInternalInput{GroupID: groupID})
	if err != nil || output.Group == nil {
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
	output, err := g.listGroupsOfMemberInternalUsecase.Run(ctx, groupapp.ListGroupsOfMemberInternalInput{AccountID: accountID})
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
	output, err := g.findGroupOfSystemUserInternalUsecase.Run(ctx, groupapp.FindGroupOfSystemUserInternalInput{SystemUserID: systemUserID})
	if err != nil || output.Group == nil {
		return "", false, err
	}
	return output.Group.ID().String(), true, nil
}

// secretItems implements group's SecretItemsPort with the vault use cases.
type secretItems struct {
	hasGroupItemsInternalUsecase *vaultapp.HasGroupItemsInternalUsecase
}

func (s secretItems) HasItems(ctx context.Context, groupID string) (bool, error) {
	output, err := s.hasGroupItemsInternalUsecase.Run(ctx, vaultapp.HasGroupItemsInternalInput{GroupID: groupID})
	return output.HasItems, err
}
