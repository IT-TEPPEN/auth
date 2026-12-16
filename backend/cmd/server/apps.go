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
