package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	clienthttp "github.com/IT-TEPPEN/auth/internal/client/httpapi"
	clientinfra "github.com/IT-TEPPEN/auth/internal/client/infra"
)

func newAppsUsecases(apps *clientinfra.PostgresAppRepository, tokens clientapp.AppTokensPort, accounts clientapp.AccountStatusPort, schemes clientdomain.Schemes) clienthttp.AppsUsecases {
	return clienthttp.AppsUsecases{
		ListAppsUsecase:    clientapp.NewListAppsUsecase(clientapp.ListAppsDeps{AppRepository: apps}),
		GetAppUsecase:      clientapp.NewGetAppUsecase(clientapp.GetAppDeps{AppRepository: apps}),
		CreateAppUsecase:   clientapp.NewCreateAppUsecase(clientapp.CreateAppDeps{AppRepository: apps, Schemes: schemes}),
		ChangeAppUsecase:   clientapp.NewChangeAppUsecase(clientapp.ChangeAppDeps{AppRepository: apps, Schemes: schemes}),
		AddOwnerUsecase:    clientapp.NewAddOwnerUsecase(clientapp.AddOwnerDeps{AppRepository: apps, AccountStatusPort: accounts}),
		StopAppUsecase:     clientapp.NewStopAppUsecase(clientapp.StopAppDeps{AppRepository: apps, AppTokensPort: tokens}),
		ResumeAppUsecase:   clientapp.NewResumeAppUsecase(clientapp.ResumeAppDeps{AppRepository: apps, AppTokensPort: tokens}),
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

func newApprovalsUsecases(apps *clientinfra.PostgresAppRepository, assertions clientapp.ClientAssertionPort, keys clientapp.AppKeyPort) clienthttp.ApprovalsUsecases {
	return clienthttp.ApprovalsUsecases{
		GetKeyStatusUsecase:         clientapp.NewGetKeyStatusUsecase(clientapp.GetKeyStatusDeps{AppRepository: apps, ClientAssertionPort: assertions}),
		RequestApprovalUsecase:      clientapp.NewRequestApprovalUsecase(clientapp.RequestApprovalDeps{AppRepository: apps, AppKeyPort: keys}),
		ListApprovalRequestsUsecase: clientapp.NewListApprovalRequestsUsecase(clientapp.ListApprovalRequestsDeps{AppRepository: apps}),
		ApproveAppUsecase:           clientapp.NewApproveAppUsecase(clientapp.ApproveAppDeps{AppRepository: apps}),
		RejectApprovalUsecase:       clientapp.NewRejectApprovalUsecase(clientapp.RejectApprovalDeps{AppRepository: apps}),
		WithdrawApprovalUsecase:     clientapp.NewWithdrawApprovalUsecase(clientapp.WithdrawApprovalDeps{AppRepository: apps}),
	}
}

// schemes are what the server allows for URLs; public apps' redirect URIs follow them.
func newSSOSettingsUsecases(settings *clientinfra.PostgresSSOSettingsRepository, apps *clientinfra.PostgresAppRepository, schemes clientdomain.Schemes) clienthttp.SSOSettingsUsecases {
	return clienthttp.SSOSettingsUsecases{
		CreateSSOUsecase: clientapp.NewCreateSSOUsecase(clientapp.CreateSSODeps{SSOSettingsRepository: settings, AppRepository: apps, Schemes: schemes}),
		GetSSOUsecase:    clientapp.NewGetSSOUsecase(clientapp.GetSSODeps{SSOSettingsRepository: settings, AppRepository: apps}),
		ChangeSSOUsecase: clientapp.NewChangeSSOUsecase(clientapp.ChangeSSODeps{SSOSettingsRepository: settings, AppRepository: apps, Schemes: schemes}),

		IssueClientSecretUsecase:     clientapp.NewIssueClientSecretUsecase(clientapp.IssueClientSecretDeps{SSOSettingsRepository: settings, AppRepository: apps}),
		SetClientSecretActiveUsecase: clientapp.NewSetClientSecretActiveUsecase(clientapp.SetClientSecretActiveDeps{SSOSettingsRepository: settings, AppRepository: apps}),
		RemoveClientSecretUsecase:    clientapp.NewRemoveClientSecretUsecase(clientapp.RemoveClientSecretDeps{SSOSettingsRepository: settings, AppRepository: apps}),
	}
}

// managedApps implements account's ManagedAppsPort with the client use cases.
type managedApps struct {
	listSolelyOwnedAppsInternalUsecase    *clientapp.ListSolelyOwnedAppsInternalUsecase
	removeOwnerFromAllAppsInternalUsecase *clientapp.RemoveOwnerFromAllAppsInternalUsecase
}

func (m managedApps) SolelyOwned(ctx context.Context, accountID int64) ([]accountapp.AppRef, error) {
	output, err := m.listSolelyOwnedAppsInternalUsecase.Run(ctx, clientapp.ListSolelyOwnedAppsInternalInput{AccountID: accountID})
	if err != nil {
		return nil, err
	}
	refs := make([]accountapp.AppRef, len(output.Apps))
	for i, app := range output.Apps {
		refs[i] = accountapp.AppRef{ID: app.ID().String(), Name: app.Name().String()}
	}
	return refs, nil
}

func (m managedApps) RemoveOwner(ctx context.Context, actorID, accountID int64) error {
	return m.removeOwnerFromAllAppsInternalUsecase.Run(ctx, clientapp.RemoveOwnerFromAllAppsInternalInput{ActorID: actorID, AccountID: accountID})
}
