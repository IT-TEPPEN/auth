package main

import (
	"context"
	"errors"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	systemuserapp "github.com/IT-TEPPEN/auth/internal/systemuser/app"
	systemuserdomain "github.com/IT-TEPPEN/auth/internal/systemuser/domain"
	systemuserhttp "github.com/IT-TEPPEN/auth/internal/systemuser/httpapi"
	systemuserinfra "github.com/IT-TEPPEN/auth/internal/systemuser/infra"
)

// systemUserUsecases are the system user use cases: those the HTTP API runs, and those only other
// contexts call through the adapters below.
type systemUserUsecases struct {
	httpUsecases                           systemuserhttp.Usecases
	listSolelyManagedSystemUsersUsecase    *systemuserapp.ListSolelyManagedSystemUsersUsecase
	deleteSystemUserWithAccessKeysUsecase  *systemuserapp.DeleteSystemUserWithAccessKeysUsecase
	removeManagerFromAllSystemUsersUsecase *systemuserapp.RemoveManagerFromAllSystemUsersUsecase
	authenticateAccessKeyUsecase           *systemuserapp.AuthenticateAccessKeyUsecase
}

func newSystemUserUsecases(db *database.DB, auditLog systemuserapp.AuditLogPort,
	accountStatus systemuserapp.AccountStatusPort) systemUserUsecases {
	repository := systemuserinfra.NewPostgresSystemUserRepository(db)
	httpUsecases := systemuserhttp.Usecases{
		ListSystemUsersUsecase: systemuserapp.NewListSystemUsersUsecase(systemuserapp.ListSystemUsersDeps{
			SystemUserRepository: repository,
		}),
		GetSystemUserUsecase: systemuserapp.NewGetSystemUserUsecase(systemuserapp.GetSystemUserDeps{
			SystemUserRepository: repository,
		}),
		CreateSystemUserUsecase: systemuserapp.NewCreateSystemUserUsecase(systemuserapp.CreateSystemUserDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		RenameSystemUserUsecase: systemuserapp.NewRenameSystemUserUsecase(systemuserapp.RenameSystemUserDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		AddApplicationURLsUsecase: systemuserapp.NewAddApplicationURLsUsecase(systemuserapp.AddApplicationURLsDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		RemoveApplicationURLsUsecase: systemuserapp.NewRemoveApplicationURLsUsecase(systemuserapp.RemoveApplicationURLsDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		DeleteSystemUserUsecase: systemuserapp.NewDeleteSystemUserUsecase(systemuserapp.DeleteSystemUserDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		SetSystemUserActiveUsecase: systemuserapp.NewSetSystemUserActiveUsecase(systemuserapp.SetSystemUserActiveDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		AddManagerUsecase: systemuserapp.NewAddManagerUsecase(systemuserapp.AddManagerDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		RemoveManagerUsecase: systemuserapp.NewRemoveManagerUsecase(systemuserapp.RemoveManagerDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		ListAccessKeysUsecase: systemuserapp.NewListAccessKeysUsecase(systemuserapp.ListAccessKeysDeps{SystemUserRepository: repository}),
		GetAccessKeyUsecase:   systemuserapp.NewGetAccessKeyUsecase(systemuserapp.GetAccessKeyDeps{SystemUserRepository: repository}),
		IssueAccessKeyUsecase: systemuserapp.NewIssueAccessKeyUsecase(systemuserapp.IssueAccessKeyDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		SetAccessKeyActiveUsecase: systemuserapp.NewSetAccessKeyActiveUsecase(systemuserapp.SetAccessKeyActiveDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		RemoveAccessKeyUsecase: systemuserapp.NewRemoveAccessKeyUsecase(systemuserapp.RemoveAccessKeyDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
	}
	return systemUserUsecases{
		httpUsecases: httpUsecases,
		listSolelyManagedSystemUsersUsecase: systemuserapp.NewListSolelyManagedSystemUsersUsecase(systemuserapp.ListSolelyManagedSystemUsersDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		deleteSystemUserWithAccessKeysUsecase: systemuserapp.NewDeleteSystemUserWithAccessKeysUsecase(systemuserapp.DeleteSystemUserWithAccessKeysDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		removeManagerFromAllSystemUsersUsecase: systemuserapp.NewRemoveManagerFromAllSystemUsersUsecase(systemuserapp.RemoveManagerFromAllSystemUsersDeps{
			TransactorPort: db, AuditLogPort: auditLog, SystemUserRepository: repository,
		}),
		authenticateAccessKeyUsecase: systemuserapp.NewAuthenticateAccessKeyUsecase(systemuserapp.AuthenticateAccessKeyDeps{
			SystemUserRepository: repository,
		}),
	}
}

// systemUserDirectory implements session's SystemUserDirectory port with the system user use cases.
type systemUserDirectory struct {
	authenticateAccessKeyUsecase *systemuserapp.AuthenticateAccessKeyUsecase
	getSystemUserUsecase         *systemuserapp.GetSystemUserUsecase
}

func (d systemUserDirectory) ByAccessKey(ctx context.Context, accessKey string) (*sessiondomain.SystemSubject, error) {
	output, err := d.authenticateAccessKeyUsecase.Run(ctx, systemuserapp.AuthenticateAccessKeyInput{AccessKey: accessKey})
	if errors.Is(err, systemuserdomain.ErrInvalidAccessKey) {
		return nil, sessionapp.ErrInvalidAccessKey
	}
	if err != nil {
		return nil, err
	}
	return systemSubject(output.SystemUser)
}

func (d systemUserDirectory) ByID(ctx context.Context, id sessiondomain.SystemUserID) (*sessiondomain.SystemSubject, error) {
	output, err := d.getSystemUserUsecase.Run(ctx, systemuserapp.GetSystemUserInput{SystemUserID: id.String()})
	if errors.Is(err, systemuserapp.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return systemSubject(output.SystemUser)
}

func systemSubject(systemUser *systemuserdomain.SystemUser) (*sessiondomain.SystemSubject, error) {
	id, err := sessiondomain.NewSystemUserID(systemUser.ID().String())
	if err != nil {
		return nil, err
	}
	urls := make([]string, 0)
	for _, url := range systemUser.ApplicationURLs() {
		urls = append(urls, url.String())
	}
	return &sessiondomain.SystemSubject{
		ID: id, Name: systemUser.Name().String(), OwnerID: systemUser.Owner().Int64(),
		Active: systemUser.IsActive(), Deleted: systemUser.IsDeleted(), ApplicationURLs: urls,
	}, nil
}

// managedSystemUsers implements account's SystemUsers port with the system user use cases.
// The use cases are set after both contexts' use cases exist, because each one uses the other.
type managedSystemUsers struct {
	listSolelyManagedSystemUsersUsecase    *systemuserapp.ListSolelyManagedSystemUsersUsecase
	setSystemUserActiveUsecase             *systemuserapp.SetSystemUserActiveUsecase
	deleteSystemUserWithAccessKeysUsecase  *systemuserapp.DeleteSystemUserWithAccessKeysUsecase
	removeManagerFromAllSystemUsersUsecase *systemuserapp.RemoveManagerFromAllSystemUsersUsecase
}

func (m *managedSystemUsers) SolelyManaged(ctx context.Context, accountID int64) ([]accountapp.SystemUserRef, error) {
	output, err := m.listSolelyManagedSystemUsersUsecase.Run(ctx, systemuserapp.ListSolelyManagedSystemUsersInput{AccountID: accountID})
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.SystemUserRef, len(output.SystemUsers))
	for i, systemUser := range output.SystemUsers {
		refs[i] = accountapp.SystemUserRef{ID: systemUser.ID().String(), Name: systemUser.Name().String(), Active: systemUser.IsActive()}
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
	return m.deleteSystemUserWithAccessKeysUsecase.Run(ctx, systemuserapp.DeleteSystemUserWithAccessKeysInput{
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
