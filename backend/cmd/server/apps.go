package main

import (
	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clienthttp "github.com/IT-TEPPEN/auth/internal/client/httpapi"
	clientinfra "github.com/IT-TEPPEN/auth/internal/client/infra"
)

func newAppsUsecases(apps *clientinfra.PostgresAppRepository, accounts clientapp.AccountStatusPort) clienthttp.AppsUsecases {
	return clienthttp.AppsUsecases{
		ListAppsUsecase:    clientapp.NewListAppsUsecase(clientapp.ListAppsDeps{AppRepository: apps}),
		GetAppUsecase:      clientapp.NewGetAppUsecase(clientapp.GetAppDeps{AppRepository: apps}),
		CreateAppUsecase:   clientapp.NewCreateAppUsecase(clientapp.CreateAppDeps{AppRepository: apps}),
		ChangeAppUsecase:   clientapp.NewChangeAppUsecase(clientapp.ChangeAppDeps{AppRepository: apps}),
		AddOwnerUsecase:    clientapp.NewAddOwnerUsecase(clientapp.AddOwnerDeps{AppRepository: apps, AccountStatusPort: accounts}),
		RemoveOwnerUsecase: clientapp.NewRemoveOwnerUsecase(clientapp.RemoveOwnerDeps{AppRepository: apps, AccountStatusPort: accounts}),
	}
}

func newGrantsUsecases(grants *clientinfra.PostgresGrantRepository, apis *clientinfra.PostgresAPIRepository, apps *clientinfra.PostgresAppRepository) clienthttp.GrantsUsecases {
	return clienthttp.GrantsUsecases{
		ListGrantsOfAppUsecase: clientapp.NewListGrantsOfAppUsecase(clientapp.ListGrantsOfAppDeps{GrantRepository: grants, AppRepository: apps}),
		ListGrantsOfAPIUsecase: clientapp.NewListGrantsOfAPIUsecase(clientapp.ListGrantsOfAPIDeps{GrantRepository: grants, APIRepository: apis, AppRepository: apps}),
		RequestGrantUsecase:    clientapp.NewRequestGrantUsecase(clientapp.RequestGrantDeps{GrantRepository: grants, APIRepository: apis, AppRepository: apps}),
		ApproveGrantUsecase:    clientapp.NewApproveGrantUsecase(clientapp.ApproveGrantDeps{GrantRepository: grants, APIRepository: apis, AppRepository: apps}),
		RejectGrantUsecase:     clientapp.NewRejectGrantUsecase(clientapp.RejectGrantDeps{GrantRepository: grants, APIRepository: apis, AppRepository: apps}),
		RevokeGrantUsecase:     clientapp.NewRevokeGrantUsecase(clientapp.RevokeGrantDeps{GrantRepository: grants, APIRepository: apis, AppRepository: apps}),
	}
}
