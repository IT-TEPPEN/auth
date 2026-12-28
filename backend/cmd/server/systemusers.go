package main

import (
	"context"
	"errors"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	systemuserapp "github.com/IT-TEPPEN/auth/internal/systemuser/app"
	systemuserhttp "github.com/IT-TEPPEN/auth/internal/systemuser/httpapi"
	systemuserinfra "github.com/IT-TEPPEN/auth/internal/systemuser/infra"
)

// systemUserUsecases are the system user use cases: those the HTTP API runs, and those only other
// contexts call through the adapters below.
type systemUserUsecases struct {
	httpUsecases                                   systemuserhttp.Usecases
	findSystemUserInternalUsecase                  *systemuserapp.FindSystemUserInternalUsecase
	listSolelyManagedSystemUsersInternalUsecase    *systemuserapp.ListSolelyManagedSystemUsersInternalUsecase
	deactivateUnmanagedSystemUserInternalUsecase   *systemuserapp.DeactivateUnmanagedSystemUserInternalUsecase
	deleteUnmanagedSystemUserInternalUsecase       *systemuserapp.DeleteUnmanagedSystemUserInternalUsecase
	removeManagerFromAllSystemUsersInternalUsecase *systemuserapp.RemoveManagerFromAllSystemUsersInternalUsecase
}

func newSystemUserUsecases(db *database.DB, auditLog audit.Log,
	accountStatus systemuserapp.AccountStatusPort, apps systemuserapp.AppPort, apis systemuserapp.APIPort) systemUserUsecases {
	repository := systemuserinfra.NewPostgresSystemUserRepository(db, auditLog)
	return systemUserUsecases{
		httpUsecases: systemuserhttp.Usecases{
			ListSystemUsersUsecase: systemuserapp.NewListSystemUsersUsecase(systemuserapp.ListSystemUsersDeps{
				SystemUserRepository: repository, AppPort: apps,
			}),
			GetSystemUserUsecase: systemuserapp.NewGetSystemUserUsecase(systemuserapp.GetSystemUserDeps{
				SystemUserRepository: repository, AppPort: apps,
			}),
			CreateSystemUserUsecase: systemuserapp.NewCreateSystemUserUsecase(systemuserapp.CreateSystemUserDeps{
				SystemUserRepository: repository, AppPort: apps,
			}),
			ChangeSystemUserUsecase: systemuserapp.NewChangeSystemUserUsecase(systemuserapp.ChangeSystemUserDeps{
				SystemUserRepository: repository, APIPort: apis,
			}),
			DeleteSystemUserUsecase: systemuserapp.NewDeleteSystemUserUsecase(systemuserapp.DeleteSystemUserDeps{
				SystemUserRepository: repository,
			}),
			AddManagerUsecase: systemuserapp.NewAddManagerUsecase(systemuserapp.AddManagerDeps{
				SystemUserRepository: repository, AccountStatusPort: accountStatus,
			}),
			RemoveManagerUsecase: systemuserapp.NewRemoveManagerUsecase(systemuserapp.RemoveManagerDeps{
				SystemUserRepository: repository, AccountStatusPort: accountStatus,
			}),
			DescribeSystemUsersUsecase: systemuserapp.NewDescribeSystemUsersUsecase(systemuserapp.DescribeSystemUsersDeps{
				AppPort: apps, APIPort: apis,
			}),
			ListAssignableScopesUsecase: systemuserapp.NewListAssignableScopesUsecase(systemuserapp.ListAssignableScopesDeps{
				SystemUserRepository: repository, AppPort: apps, APIPort: apis,
			}),
		},
		findSystemUserInternalUsecase: systemuserapp.NewFindSystemUserInternalUsecase(systemuserapp.FindSystemUserInternalDeps{SystemUserRepository: repository}),
		listSolelyManagedSystemUsersInternalUsecase: systemuserapp.NewListSolelyManagedSystemUsersInternalUsecase(systemuserapp.ListSolelyManagedSystemUsersInternalDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		deactivateUnmanagedSystemUserInternalUsecase: systemuserapp.NewDeactivateUnmanagedSystemUserInternalUsecase(systemuserapp.DeactivateUnmanagedSystemUserInternalDeps{
			SystemUserRepository: repository,
		}),
		deleteUnmanagedSystemUserInternalUsecase: systemuserapp.NewDeleteUnmanagedSystemUserInternalUsecase(systemuserapp.DeleteUnmanagedSystemUserInternalDeps{
			SystemUserRepository: repository,
		}),
		removeManagerFromAllSystemUsersInternalUsecase: systemuserapp.NewRemoveManagerFromAllSystemUsersInternalUsecase(systemuserapp.RemoveManagerFromAllSystemUsersInternalDeps{
			SystemUserRepository: repository,
		}),
	}
}

// appReader implements systemuser's AppPort with the client use cases.
type appReader struct {
	findAppInternalUsecase *clientapp.FindAppInternalUsecase
}

func (r appReader) Find(ctx context.Context, appID string) (systemuserapp.App, bool, error) {
	output, err := r.findAppInternalUsecase.Run(ctx, clientapp.FindAppInternalInput{AppID: appID})
	if err != nil || output.App == nil {
		return systemuserapp.App{}, false, err
	}
	owners := make([]int64, 0)
	for _, owner := range output.App.Owners() {
		owners = append(owners, owner.Int64())
	}
	return systemuserapp.App{Name: output.App.Name().String(), Owners: owners, Approved: output.App.Approval() != nil}, true, nil
}

// apiReader implements systemuser's APIPort with the client use cases.
type apiReader struct {
	listSystemUserScopesInternalUsecase *clientapp.ListSystemUserScopesInternalUsecase
	listAPIsUsecase                     *clientapp.ListAPIsUsecase
}

func (r apiReader) ScopesForSystemUsers(ctx context.Context, appID string) ([]systemuserapp.APIScope, error) {
	output, err := r.listSystemUserScopesInternalUsecase.Run(ctx, clientapp.ListSystemUserScopesInternalInput{AppID: appID})
	if err != nil {
		return nil, err
	}
	scopes := make([]systemuserapp.APIScope, len(output.Scopes))
	for i, scope := range output.Scopes {
		scopes[i] = systemuserapp.APIScope{
			APIID: scope.API.ID().String(), APIName: scope.API.Name().String(),
			Scope: scope.Scope.Name().String(), Description: scope.Scope.Description().String(),
		}
	}
	return scopes, nil
}

func (r apiReader) Names(ctx context.Context) (map[string]string, error) {
	output, err := r.listAPIsUsecase.Run(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(output.APIs))
	for _, api := range output.APIs {
		names[api.ID().String()] = api.Name().String()
	}
	return names, nil
}

// managedSystemUsers implements account's SystemUsers port with the system user use cases.
// The use cases are set after both contexts' use cases exist, because each one uses the other.
type managedSystemUsers struct {
	listSolelyManagedSystemUsersInternalUsecase    *systemuserapp.ListSolelyManagedSystemUsersInternalUsecase
	deactivateUnmanagedSystemUserInternalUsecase   *systemuserapp.DeactivateUnmanagedSystemUserInternalUsecase
	deleteUnmanagedSystemUserInternalUsecase       *systemuserapp.DeleteUnmanagedSystemUserInternalUsecase
	removeManagerFromAllSystemUsersInternalUsecase *systemuserapp.RemoveManagerFromAllSystemUsersInternalUsecase
}

func (m *managedSystemUsers) SolelyManaged(ctx context.Context, accountID int64) ([]accountapp.SystemUserRef, error) {
	output, err := m.listSolelyManagedSystemUsersInternalUsecase.Run(ctx, systemuserapp.ListSolelyManagedSystemUsersInternalInput{AccountID: accountID})
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.SystemUserRef, len(output.SystemUsers))
	for i, systemUser := range output.SystemUsers {
		refs[i] = accountapp.SystemUserRef{ID: systemUser.ID().String(), AppID: systemUser.App().String(), Name: systemUser.Name().String(), Active: systemUser.IsActive()}
	}
	return refs, nil
}

func (m *managedSystemUsers) Deactivate(ctx context.Context, actorID int64, id string) error {
	return m.deactivateUnmanagedSystemUserInternalUsecase.Run(ctx, systemuserapp.DeactivateUnmanagedSystemUserInternalInput{ActorID: actorID, SystemUserID: id})
}

func (m *managedSystemUsers) Delete(ctx context.Context, actorID int64, id string) error {
	return m.deleteUnmanagedSystemUserInternalUsecase.Run(ctx, systemuserapp.DeleteUnmanagedSystemUserInternalInput{ActorID: actorID, SystemUserID: id})
}

func (m *managedSystemUsers) RemoveManager(ctx context.Context, actorID, accountID int64) ([]string, error) {
	output, err := m.removeManagerFromAllSystemUsersInternalUsecase.Run(ctx, systemuserapp.RemoveManagerFromAllSystemUsersInternalInput{
		ActorID: actorID, AccountID: accountID,
	})
	return output.SystemUserIDs, err
}

// systemUserManagers implements group's SystemUserPort with the systemuser use cases.
type systemUserManagers struct {
	findSystemUserInternalUsecase *systemuserapp.FindSystemUserInternalUsecase
}

func (r systemUserManagers) ManagersOf(ctx context.Context, systemUserID string) ([]int64, bool, error) {
	output, err := r.findSystemUserInternalUsecase.Run(ctx, systemuserapp.FindSystemUserInternalInput{SystemUserID: systemUserID})
	if errors.Is(err, systemuserapp.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if output.SystemUser.IsDeleted() {
		return nil, false, nil
	}
	managers := output.SystemUser.Managers()
	ids := make([]int64, len(managers))
	for i, manager := range managers {
		ids[i] = manager.Int64()
	}
	return ids, true, nil
}
