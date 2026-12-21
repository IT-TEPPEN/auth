package main

import (
	"context"
	"errors"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	systemuserapp "github.com/IT-TEPPEN/auth/internal/systemuser/app"
	systemuserhttp "github.com/IT-TEPPEN/auth/internal/systemuser/httpapi"
	systemuserinfra "github.com/IT-TEPPEN/auth/internal/systemuser/infra"
)

// systemUserUsecases are the system user use cases: those the HTTP API runs, and those only other
// contexts call through the adapters below.
type systemUserUsecases struct {
	httpUsecases                           systemuserhttp.Usecases
	listSolelyManagedSystemUsersUsecase    *systemuserapp.ListSolelyManagedSystemUsersUsecase
	setSystemUserActiveUsecase             *systemuserapp.SetSystemUserActiveUsecase
	removeManagerFromAllSystemUsersUsecase *systemuserapp.RemoveManagerFromAllSystemUsersUsecase
}

func newSystemUserUsecases(db *database.DB, auditLog systemuserinfra.AuditLogWriter,
	accountStatus systemuserapp.AccountStatusPort, apps systemuserapp.AppPort) systemUserUsecases {
	repository := systemuserinfra.NewPostgresSystemUserRepository(db, auditLog)
	return systemUserUsecases{
		httpUsecases: systemuserhttp.Usecases{
			ListSystemUsersUsecase: systemuserapp.NewListSystemUsersUsecase(systemuserapp.ListSystemUsersDeps{
				SystemUserRepository: repository,
			}),
			GetSystemUserUsecase: systemuserapp.NewGetSystemUserUsecase(systemuserapp.GetSystemUserDeps{
				SystemUserRepository: repository,
			}),
			CreateSystemUserUsecase: systemuserapp.NewCreateSystemUserUsecase(systemuserapp.CreateSystemUserDeps{
				SystemUserRepository: repository, AppPort: apps,
			}),
			ChangeSystemUserUsecase: systemuserapp.NewChangeSystemUserUsecase(systemuserapp.ChangeSystemUserDeps{
				SystemUserRepository: repository,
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
			FindAppNamesUsecase: systemuserapp.NewFindAppNamesUsecase(systemuserapp.FindAppNamesDeps{AppPort: apps}),
		},
		listSolelyManagedSystemUsersUsecase: systemuserapp.NewListSolelyManagedSystemUsersUsecase(systemuserapp.ListSolelyManagedSystemUsersDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		setSystemUserActiveUsecase: systemuserapp.NewSetSystemUserActiveUsecase(systemuserapp.SetSystemUserActiveDeps{
			SystemUserRepository: repository,
		}),
		removeManagerFromAllSystemUsersUsecase: systemuserapp.NewRemoveManagerFromAllSystemUsersUsecase(systemuserapp.RemoveManagerFromAllSystemUsersDeps{
			SystemUserRepository: repository,
		}),
	}
}

// appReader implements systemuser's AppPort with the client use cases.
type appReader struct {
	findAppUsecase *clientapp.FindAppUsecase
}

func (r appReader) Find(ctx context.Context, appID string) (systemuserapp.App, bool, error) {
	output, err := r.findAppUsecase.Run(ctx, clientapp.FindAppInput{AppID: appID})
	if err != nil || output.App == nil {
		return systemuserapp.App{}, false, err
	}
	owners := make([]int64, 0)
	for _, owner := range output.App.Owners() {
		owners = append(owners, owner.Int64())
	}
	return systemuserapp.App{Name: output.App.Name().String(), Owners: owners, Approved: output.App.Approval() != nil}, true, nil
}

// managedSystemUsers implements account's SystemUsers port with the system user use cases.
// The use cases are set after both contexts' use cases exist, because each one uses the other.
type managedSystemUsers struct {
	listSolelyManagedSystemUsersUsecase    *systemuserapp.ListSolelyManagedSystemUsersUsecase
	setSystemUserActiveUsecase             *systemuserapp.SetSystemUserActiveUsecase
	deleteSystemUserUsecase                *systemuserapp.DeleteSystemUserUsecase
	removeManagerFromAllSystemUsersUsecase *systemuserapp.RemoveManagerFromAllSystemUsersUsecase
}

func (m *managedSystemUsers) SolelyManaged(ctx context.Context, accountID int64) ([]accountapp.SystemUserRef, error) {
	output, err := m.listSolelyManagedSystemUsersUsecase.Run(ctx, systemuserapp.ListSolelyManagedSystemUsersInput{AccountID: accountID})
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.SystemUserRef, len(output.SystemUsers))
	for i, systemUser := range output.SystemUsers {
		refs[i] = accountapp.SystemUserRef{ID: systemUser.ID().String(), AppID: systemUser.App().String(), Name: systemUser.Name().String(), Active: systemUser.IsActive()}
	}
	return refs, nil
}

// The methods act as an admin: only admins deactivate and delete users, and the system user's managers
// may all be leaving.
func (m *managedSystemUsers) Deactivate(ctx context.Context, actorID int64, id string) error {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return err
	}
	_, err = m.setSystemUserActiveUsecase.Run(ctx, systemuserapp.SetSystemUserActiveInput{
		Actor: admin, SystemUserID: id, Active: false,
	})
	return err
}

func (m *managedSystemUsers) Delete(ctx context.Context, actorID int64, id string) error {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return err
	}
	return m.deleteSystemUserUsecase.Run(ctx, systemuserapp.DeleteSystemUserInput{
		Actor: admin, SystemUserID: id,
	})
}

func (m *managedSystemUsers) RemoveManager(ctx context.Context, actorID, accountID int64) ([]string, error) {
	admin, err := principal.User(actorID, true)
	if err != nil {
		return nil, err
	}
	output, err := m.removeManagerFromAllSystemUsersUsecase.Run(ctx, systemuserapp.RemoveManagerFromAllSystemUsersInput{
		Actor: admin, AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return output.SystemUserIDs, nil
}

// systemUserManagers implements group's SystemUserPort with the systemuser use cases.
type systemUserManagers struct {
	getSystemUserUsecase *systemuserapp.GetSystemUserUsecase
}

func (r systemUserManagers) ManagersOf(ctx context.Context, systemUserID string) ([]int64, bool, error) {
	output, err := r.getSystemUserUsecase.Run(ctx, systemuserapp.GetSystemUserInput{SystemUserID: systemUserID})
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
