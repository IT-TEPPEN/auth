package main

import (
	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	accounthttp "github.com/IT-TEPPEN/auth/internal/account/httpapi"
	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
)

// accountUsecases are the account use cases: those the handler serves, and those other contexts
// read through cmd's adapters.
type accountUsecases struct {
	httpUsecases            accounthttp.Usecases
	listAccountsByIDUsecase *accountapp.ListAccountsByIDUsecase
}

func newAccountUsecases(accounts *accountinfra.PostgresAccountRepository, organizations accountapp.OrganizationDirectoryPort,
	adminEmail string) accountUsecases {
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
		},
		listAccountsByIDUsecase: accountapp.NewListAccountsByIDUsecase(accountapp.ListAccountsByIDDeps{AccountRepository: accounts}),
	}
}
