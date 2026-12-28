package main

import (
	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	accounthttp "github.com/IT-TEPPEN/auth/internal/account/httpapi"
	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
)

// accountUsecases are the account use cases: those the handler serves, and those other contexts
// read through cmd's adapters.
type accountUsecases struct {
	httpUsecases                    accounthttp.Usecases
	listAccountsByIDInternalUsecase *accountapp.ListAccountsByIDInternalUsecase
	getAccountInternalUsecase       *accountapp.GetAccountInternalUsecase
	ensureAdminInternalUsecase      *accountapp.EnsureAdminInternalUsecase
}

// accountPorts are what the account use cases are built from.
type accountPorts struct {
	accounts      *accountinfra.PostgresAccountRepository
	attempts      *accountinfra.PostgresSignInAttemptRepository
	hasher        accountapp.PasswordHasherPort
	notifier      accountapp.NotifierPort
	auditLog      accountapp.AuditLogPort
	organizations accountapp.OrganizationDirectoryPort
	sessions      accountapp.SessionRevokerPort
	systemUsers   accountapp.ManagedSystemUsersPort
	groups        accountapp.ManagedGroupsPort
	apps          accountapp.ManagedAppsPort
	adminEmail    string
	// apHost is the host used in email links (AP_HOST).
	apHost string
}

func newAccountUsecases(p accountPorts) accountUsecases {
	accounts, organizations, adminEmail := p.accounts, p.organizations, p.adminEmail
	return accountUsecases{
		httpUsecases: accounthttp.Usecases{
			ListUsersUsecase: accountapp.NewListUsersUsecase(accountapp.ListUsersDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations, AdminEmail: adminEmail,
			}),
			GetUserUsecase: accountapp.NewGetUserUsecase(accountapp.GetUserDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations,
			}),
			RegisterProfileUsecase: accountapp.NewRegisterProfileUsecase(accountapp.RegisterProfileDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations,
			}),
			UpdateProfileUsecase: accountapp.NewUpdateProfileUsecase(accountapp.UpdateProfileDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations,
			}),
			SetAdminUsecase: accountapp.NewSetAdminUsecase(accountapp.SetAdminDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations,
			}),
			AssignOrganizationUsecase: accountapp.NewAssignOrganizationUsecase(accountapp.AssignOrganizationDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations,
			}),
			UnassignOrganizationUsecase: accountapp.NewUnassignOrganizationUsecase(accountapp.UnassignOrganizationDeps{
				AccountRepository: accounts,
			}),
			SendPasswordResetLinkUsecase: accountapp.NewSendPasswordResetLinkUsecase(accountapp.SendPasswordResetLinkDeps{
				AccountRepository: accounts, NotifierPort: p.notifier, AuditLogPort: p.auditLog, APHost: p.apHost,
			}),
			ExchangeResetCodeUsecase: accountapp.NewExchangeResetCodeUsecase(accountapp.ExchangeResetCodeDeps{
				AccountRepository: accounts,
			}),
			ResetPasswordUsecase: accountapp.NewResetPasswordUsecase(accountapp.ResetPasswordDeps{
				AccountRepository: accounts, PasswordHasherPort: p.hasher,
			}),
			UpdatePasswordUsecase: accountapp.NewUpdatePasswordUsecase(accountapp.UpdatePasswordDeps{
				AccountRepository: accounts, PasswordHasherPort: p.hasher, AuditLogPort: p.auditLog,
			}),
			SendVerificationCodeUsecase: accountapp.NewSendVerificationCodeUsecase(accountapp.SendVerificationCodeDeps{
				AccountRepository: accounts, NotifierPort: p.notifier,
			}),
			VerifyEmailUsecase: accountapp.NewVerifyEmailUsecase(accountapp.VerifyEmailDeps{
				AccountRepository: accounts, NotifierPort: p.notifier,
			}),
			SignUpUsecase: accountapp.NewSignUpUsecase(accountapp.SignUpDeps{
				AccountRepository: accounts, SignInAttemptRepository: p.attempts, PasswordHasherPort: p.hasher,
			}),
			SignInUsecase: accountapp.NewSignInUsecase(accountapp.SignInDeps{
				AccountRepository: accounts, SignInAttemptRepository: p.attempts, PasswordHasherPort: p.hasher,
				NotifierPort: p.notifier, AuditLogPort: p.auditLog,
			}),
			CreateUserUsecase: accountapp.NewCreateUserUsecase(accountapp.CreateUserDeps{
				AccountRepository: accounts, PasswordHasherPort: p.hasher, NotifierPort: p.notifier, APHost: p.apHost,
			}),
			SetUserActiveUsecase: accountapp.NewSetUserActiveUsecase(accountapp.SetUserActiveDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations, SessionRevokerPort: p.sessions,
				ManagedSystemUsersPort: p.systemUsers, ManagedGroupsPort: p.groups, ManagedAppsPort: p.apps, AdminEmail: adminEmail,
			}),
			DeleteUserUsecase: accountapp.NewDeleteUserUsecase(accountapp.DeleteUserDeps{
				AccountRepository: accounts, OrganizationDirectoryPort: organizations, SessionRevokerPort: p.sessions,
				ManagedSystemUsersPort: p.systemUsers, ManagedGroupsPort: p.groups, ManagedAppsPort: p.apps, PasswordHasherPort: p.hasher, AdminEmail: adminEmail,
			}),
		},
		listAccountsByIDInternalUsecase: accountapp.NewListAccountsByIDInternalUsecase(accountapp.ListAccountsByIDInternalDeps{AccountRepository: accounts}),
		getAccountInternalUsecase:       accountapp.NewGetAccountInternalUsecase(accountapp.GetAccountInternalDeps{AccountRepository: accounts}),
		ensureAdminInternalUsecase: accountapp.NewEnsureAdminInternalUsecase(accountapp.EnsureAdminInternalDeps{
			AccountRepository: accounts, PasswordHasherPort: p.hasher,
		}),
	}
}
