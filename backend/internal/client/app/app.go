// Package app is the public entry point of the client context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type (
	ListAPIsUsecase = usecase.ListAPIsUsecase
	ListAPIsDeps    = usecase.ListAPIsDeps
	ListAPIsOutput  = usecase.ListAPIsOutput

	GetAPIUsecase = usecase.GetAPIUsecase
	GetAPIDeps    = usecase.GetAPIDeps
	GetAPIInput   = usecase.GetAPIInput
	GetAPIOutput  = usecase.GetAPIOutput

	KeepSelfAPIInternalUsecase = usecase.KeepSelfAPIInternalUsecase
	KeepSelfAPIInternalDeps    = usecase.KeepSelfAPIInternalDeps
	KeepSelfAPIInternalInput   = usecase.KeepSelfAPIInternalInput

	RegisterAPIUsecase = usecase.RegisterAPIUsecase
	RegisterAPIDeps    = usecase.RegisterAPIDeps
	RegisterAPIInput   = usecase.RegisterAPIInput
	ScopeInput         = usecase.ScopeInput
	RegisterAPIOutput  = usecase.RegisterAPIOutput
)

type (
	ChangeAPIUsecase = usecase.ChangeAPIUsecase
	ChangeAPIDeps    = usecase.ChangeAPIDeps
	ChangeAPIInput   = usecase.ChangeAPIInput
	ChangeAPIOutput  = usecase.ChangeAPIOutput
)

type (
	CreateAppUsecase = usecase.CreateAppUsecase
	CreateAppDeps    = usecase.CreateAppDeps
	CreateAppInput   = usecase.CreateAppInput
	CreateAppOutput  = usecase.CreateAppOutput

	ListAppsUsecase = usecase.ListAppsUsecase
	ListAppsDeps    = usecase.ListAppsDeps
	ListAppsInput   = usecase.ListAppsInput
	ListAppsOutput  = usecase.ListAppsOutput

	GetAppUsecase = usecase.GetAppUsecase
	GetAppDeps    = usecase.GetAppDeps
	GetAppInput   = usecase.GetAppInput
	GetAppOutput  = usecase.GetAppOutput

	ListSolelyOwnedAppsInternalUsecase = usecase.ListSolelyOwnedAppsInternalUsecase
	ListSolelyOwnedAppsInternalDeps    = usecase.ListSolelyOwnedAppsInternalDeps
	ListSolelyOwnedAppsInternalInput   = usecase.ListSolelyOwnedAppsInternalInput
	ListSolelyOwnedAppsInternalOutput  = usecase.ListSolelyOwnedAppsInternalOutput

	RemoveOwnerFromAllAppsInternalUsecase = usecase.RemoveOwnerFromAllAppsInternalUsecase
	RemoveOwnerFromAllAppsInternalDeps    = usecase.RemoveOwnerFromAllAppsInternalDeps
	RemoveOwnerFromAllAppsInternalInput   = usecase.RemoveOwnerFromAllAppsInternalInput

	FindAppInternalUsecase = usecase.FindAppInternalUsecase
	FindAppInternalDeps    = usecase.FindAppInternalDeps
	FindAppInternalInput   = usecase.FindAppInternalInput
	FindAppInternalOutput  = usecase.FindAppInternalOutput

	CheckTokenAssertionInternalUsecase = usecase.CheckTokenAssertionInternalUsecase
	CheckTokenAssertionInternalDeps    = usecase.CheckTokenAssertionInternalDeps
	CheckTokenAssertionInternalInput   = usecase.CheckTokenAssertionInternalInput
	CheckTokenAssertionInternalOutput  = usecase.CheckTokenAssertionInternalOutput

	FindAPIInternalUsecase = usecase.FindAPIInternalUsecase
	FindAPIInternalDeps    = usecase.FindAPIInternalDeps
	FindAPIInternalInput   = usecase.FindAPIInternalInput
	FindAPIInternalOutput  = usecase.FindAPIInternalOutput

	ListSystemUserScopesInternalUsecase = usecase.ListSystemUserScopesInternalUsecase
	ListSystemUserScopesInternalDeps    = usecase.ListSystemUserScopesInternalDeps
	ListSystemUserScopesInternalInput   = usecase.ListSystemUserScopesInternalInput
	ListSystemUserScopesInternalOutput  = usecase.ListSystemUserScopesInternalOutput

	FindSignInClientInternalUsecase = usecase.FindSignInClientInternalUsecase
	FindSignInClientInternalDeps    = usecase.FindSignInClientInternalDeps
	FindSignInClientInternalInput   = usecase.FindSignInClientInternalInput
	FindSignInClientInternalOutput  = usecase.FindSignInClientInternalOutput

	AuthenticateClientInternalUsecase = usecase.AuthenticateClientInternalUsecase
	AuthenticateClientInternalDeps    = usecase.AuthenticateClientInternalDeps
	AuthenticateClientInternalInput   = usecase.AuthenticateClientInternalInput
	AuthenticateClientInternalOutput  = usecase.AuthenticateClientInternalOutput

	CheckSignInAllowedInternalUsecase = usecase.CheckSignInAllowedInternalUsecase
	CheckSignInAllowedInternalDeps    = usecase.CheckSignInAllowedInternalDeps
	CheckSignInAllowedInternalInput   = usecase.CheckSignInAllowedInternalInput
	CheckSignInAllowedInternalOutput  = usecase.CheckSignInAllowedInternalOutput
	GiveConsentInternalUsecase        = usecase.GiveConsentInternalUsecase
	GiveConsentInternalDeps           = usecase.GiveConsentInternalDeps
	GiveConsentInternalInput          = usecase.GiveConsentInternalInput

	SSOClient       = usecase.SSOClient
	SystemUserScope = usecase.SystemUserScope

	ChangeAppUsecase = usecase.ChangeAppUsecase
	ChangeAppDeps    = usecase.ChangeAppDeps
	ChangeAppInput   = usecase.ChangeAppInput
	ChangeAppOutput  = usecase.ChangeAppOutput

	AddOwnerUsecase = usecase.AddOwnerUsecase
	AddOwnerDeps    = usecase.AddOwnerDeps
	AddOwnerInput   = usecase.AddOwnerInput
	AddOwnerOutput  = usecase.AddOwnerOutput

	RemoveOwnerUsecase = usecase.RemoveOwnerUsecase
	RemoveOwnerDeps    = usecase.RemoveOwnerDeps
	RemoveOwnerInput   = usecase.RemoveOwnerInput
	RemoveOwnerOutput  = usecase.RemoveOwnerOutput

	AccountStatusPort = port.AccountStatusPort
)

type (
	CreateSSOUsecase = usecase.CreateSSOUsecase
	CreateSSODeps    = usecase.CreateSSODeps
	CreateSSOInput   = usecase.CreateSSOInput
	CreateSSOOutput  = usecase.CreateSSOOutput

	GetSSOUsecase = usecase.GetSSOUsecase
	GetSSODeps    = usecase.GetSSODeps
	GetSSOInput   = usecase.GetSSOInput
	GetSSOOutput  = usecase.GetSSOOutput

	ChangeSSOUsecase = usecase.ChangeSSOUsecase
	ChangeSSODeps    = usecase.ChangeSSODeps
	ChangeSSOInput   = usecase.ChangeSSOInput
	ChangeSSOOutput  = usecase.ChangeSSOOutput

	IssueClientSecretUsecase = usecase.IssueClientSecretUsecase
	IssueClientSecretDeps    = usecase.IssueClientSecretDeps
	IssueClientSecretInput   = usecase.IssueClientSecretInput
	IssueClientSecretOutput  = usecase.IssueClientSecretOutput

	SetClientSecretActiveUsecase = usecase.SetClientSecretActiveUsecase
	SetClientSecretActiveDeps    = usecase.SetClientSecretActiveDeps
	SetClientSecretActiveInput   = usecase.SetClientSecretActiveInput
	SetClientSecretActiveOutput  = usecase.SetClientSecretActiveOutput

	RemoveClientSecretUsecase = usecase.RemoveClientSecretUsecase
	RemoveClientSecretDeps    = usecase.RemoveClientSecretDeps
	RemoveClientSecretInput   = usecase.RemoveClientSecretInput
)

type (
	RequestGrantUsecase = usecase.RequestGrantUsecase
	RequestGrantDeps    = usecase.RequestGrantDeps
	RequestGrantInput   = usecase.RequestGrantInput
	RequestGrantOutput  = usecase.RequestGrantOutput

	ApproveGrantUsecase = usecase.ApproveGrantUsecase
	ApproveGrantDeps    = usecase.ApproveGrantDeps
	ApproveGrantInput   = usecase.ApproveGrantInput
	ApproveGrantOutput  = usecase.ApproveGrantOutput

	RejectGrantUsecase = usecase.RejectGrantUsecase
	RejectGrantDeps    = usecase.RejectGrantDeps
	RejectGrantInput   = usecase.RejectGrantInput
	RejectGrantOutput  = usecase.RejectGrantOutput

	RevokeGrantUsecase = usecase.RevokeGrantUsecase
	RevokeGrantDeps    = usecase.RevokeGrantDeps
	RevokeGrantInput   = usecase.RevokeGrantInput

	ListGrantsOfAppUsecase = usecase.ListGrantsOfAppUsecase
	ListGrantsOfAppDeps    = usecase.ListGrantsOfAppDeps
	ListGrantsOfAppInput   = usecase.ListGrantsOfAppInput
	ListGrantsOfAppOutput  = usecase.ListGrantsOfAppOutput

	ListGrantsOfAPIUsecase = usecase.ListGrantsOfAPIUsecase
	ListGrantsOfAPIDeps    = usecase.ListGrantsOfAPIDeps
	ListGrantsOfAPIInput   = usecase.ListGrantsOfAPIInput
	ListGrantsOfAPIOutput  = usecase.ListGrantsOfAPIOutput
)

type (
	GetKeyStatusUsecase = usecase.GetKeyStatusUsecase
	GetKeyStatusDeps    = usecase.GetKeyStatusDeps
	GetKeyStatusInput   = usecase.GetKeyStatusInput
	GetKeyStatusOutput  = usecase.GetKeyStatusOutput

	RequestApprovalUsecase = usecase.RequestApprovalUsecase
	RequestApprovalDeps    = usecase.RequestApprovalDeps
	RequestApprovalInput   = usecase.RequestApprovalInput
	RequestApprovalOutput  = usecase.RequestApprovalOutput

	ListApprovalRequestsUsecase = usecase.ListApprovalRequestsUsecase
	ListApprovalRequestsDeps    = usecase.ListApprovalRequestsDeps
	ListApprovalRequestsInput   = usecase.ListApprovalRequestsInput
	ListApprovalRequestsOutput  = usecase.ListApprovalRequestsOutput

	ApproveAppUsecase = usecase.ApproveAppUsecase
	ApproveAppDeps    = usecase.ApproveAppDeps
	ApproveAppInput   = usecase.ApproveAppInput
	ApproveAppOutput  = usecase.ApproveAppOutput

	RejectApprovalUsecase = usecase.RejectApprovalUsecase
	RejectApprovalDeps    = usecase.RejectApprovalDeps
	RejectApprovalInput   = usecase.RejectApprovalInput
	RejectApprovalOutput  = usecase.RejectApprovalOutput

	WithdrawApprovalUsecase = usecase.WithdrawApprovalUsecase
	WithdrawApprovalDeps    = usecase.WithdrawApprovalDeps
	WithdrawApprovalInput   = usecase.WithdrawApprovalInput

	AppKeyPort          = port.AppKeyPort
	ClientAssertionPort = port.ClientAssertionPort
	TokenAssertionPort  = port.TokenAssertionPort
)

var (
	ErrNotAllowedRegisterAPI = usecase.ErrNotAllowedRegisterAPI
	ErrNotAllowedChangeAPI   = usecase.ErrNotAllowedChangeAPI
	ErrNotAllowedReadApp     = usecase.ErrNotAllowedReadApp
	ErrNotAllowedChangeApp   = usecase.ErrNotAllowedChangeApp
	ErrAccountNotFound       = usecase.ErrAccountNotFound
	ErrNoActiveOwnerLeft     = usecase.ErrNoActiveOwnerLeft

	ErrNotAllowedRequestGrant = usecase.ErrNotAllowedRequestGrant
	ErrNotAllowedDecideGrant  = usecase.ErrNotAllowedDecideGrant
	ErrNotAllowedRevokeGrant  = usecase.ErrNotAllowedRevokeGrant
	ErrNotAllowedReadGrants   = usecase.ErrNotAllowedReadGrants

	ErrNotAllowedRequestApproval      = usecase.ErrNotAllowedRequestApproval
	ErrNotAllowedReadApprovalRequests = usecase.ErrNotAllowedReadApprovalRequests
	ErrNotAllowedApproveApp           = usecase.ErrNotAllowedApproveApp
	ErrNotAllowedChangeSSO            = usecase.ErrNotAllowedChangeSSO
	ErrInvalidClientAssertion         = usecase.ErrInvalidClientAssertion
	ErrAppKeyNotFetched               = usecase.ErrAppKeyNotFetched
	ErrPastedKeyOfAppWithURL          = usecase.ErrPastedKeyOfAppWithURL
)

func NewCreateSSOUsecase(d CreateSSODeps) *CreateSSOUsecase {
	return usecase.NewCreateSSOUsecase(d)
}

func NewGetSSOUsecase(d GetSSODeps) *GetSSOUsecase {
	return usecase.NewGetSSOUsecase(d)
}

func NewChangeSSOUsecase(d ChangeSSODeps) *ChangeSSOUsecase {
	return usecase.NewChangeSSOUsecase(d)
}

func NewIssueClientSecretUsecase(d IssueClientSecretDeps) *IssueClientSecretUsecase {
	return usecase.NewIssueClientSecretUsecase(d)
}

func NewSetClientSecretActiveUsecase(d SetClientSecretActiveDeps) *SetClientSecretActiveUsecase {
	return usecase.NewSetClientSecretActiveUsecase(d)
}

func NewRemoveClientSecretUsecase(d RemoveClientSecretDeps) *RemoveClientSecretUsecase {
	return usecase.NewRemoveClientSecretUsecase(d)
}

func NewGetKeyStatusUsecase(d GetKeyStatusDeps) *GetKeyStatusUsecase {
	return usecase.NewGetKeyStatusUsecase(d)
}

func NewRequestApprovalUsecase(d RequestApprovalDeps) *RequestApprovalUsecase {
	return usecase.NewRequestApprovalUsecase(d)
}

func NewListApprovalRequestsUsecase(d ListApprovalRequestsDeps) *ListApprovalRequestsUsecase {
	return usecase.NewListApprovalRequestsUsecase(d)
}

func NewApproveAppUsecase(d ApproveAppDeps) *ApproveAppUsecase {
	return usecase.NewApproveAppUsecase(d)
}

func NewRejectApprovalUsecase(d RejectApprovalDeps) *RejectApprovalUsecase {
	return usecase.NewRejectApprovalUsecase(d)
}

func NewWithdrawApprovalUsecase(d WithdrawApprovalDeps) *WithdrawApprovalUsecase {
	return usecase.NewWithdrawApprovalUsecase(d)
}

func NewRequestGrantUsecase(d RequestGrantDeps) *RequestGrantUsecase {
	return usecase.NewRequestGrantUsecase(d)
}

func NewApproveGrantUsecase(d ApproveGrantDeps) *ApproveGrantUsecase {
	return usecase.NewApproveGrantUsecase(d)
}

func NewRejectGrantUsecase(d RejectGrantDeps) *RejectGrantUsecase {
	return usecase.NewRejectGrantUsecase(d)
}

func NewRevokeGrantUsecase(d RevokeGrantDeps) *RevokeGrantUsecase {
	return usecase.NewRevokeGrantUsecase(d)
}

func NewListGrantsOfAppUsecase(d ListGrantsOfAppDeps) *ListGrantsOfAppUsecase {
	return usecase.NewListGrantsOfAppUsecase(d)
}

func NewListGrantsOfAPIUsecase(d ListGrantsOfAPIDeps) *ListGrantsOfAPIUsecase {
	return usecase.NewListGrantsOfAPIUsecase(d)
}

func NewCreateAppUsecase(d CreateAppDeps) *CreateAppUsecase { return usecase.NewCreateAppUsecase(d) }

func NewListAppsUsecase(d ListAppsDeps) *ListAppsUsecase { return usecase.NewListAppsUsecase(d) }

func NewGetAppUsecase(d GetAppDeps) *GetAppUsecase { return usecase.NewGetAppUsecase(d) }

func NewListSolelyOwnedAppsInternalUsecase(d ListSolelyOwnedAppsInternalDeps) *ListSolelyOwnedAppsInternalUsecase {
	return usecase.NewListSolelyOwnedAppsInternalUsecase(d)
}

func NewRemoveOwnerFromAllAppsInternalUsecase(d RemoveOwnerFromAllAppsInternalDeps) *RemoveOwnerFromAllAppsInternalUsecase {
	return usecase.NewRemoveOwnerFromAllAppsInternalUsecase(d)
}

func NewFindAppInternalUsecase(d FindAppInternalDeps) *FindAppInternalUsecase {
	return usecase.NewFindAppInternalUsecase(d)
}

func NewCheckTokenAssertionInternalUsecase(d CheckTokenAssertionInternalDeps) *CheckTokenAssertionInternalUsecase {
	return usecase.NewCheckTokenAssertionInternalUsecase(d)
}

func NewFindAPIInternalUsecase(d FindAPIInternalDeps) *FindAPIInternalUsecase {
	return usecase.NewFindAPIInternalUsecase(d)
}

func NewListSystemUserScopesInternalUsecase(d ListSystemUserScopesInternalDeps) *ListSystemUserScopesInternalUsecase {
	return usecase.NewListSystemUserScopesInternalUsecase(d)
}

func NewAuthenticateClientInternalUsecase(d AuthenticateClientInternalDeps) *AuthenticateClientInternalUsecase {
	return usecase.NewAuthenticateClientInternalUsecase(d)
}

func NewFindSignInClientInternalUsecase(d FindSignInClientInternalDeps) *FindSignInClientInternalUsecase {
	return usecase.NewFindSignInClientInternalUsecase(d)
}

func NewCheckSignInAllowedInternalUsecase(d CheckSignInAllowedInternalDeps) *CheckSignInAllowedInternalUsecase {
	return usecase.NewCheckSignInAllowedInternalUsecase(d)
}

func NewGiveConsentInternalUsecase(d GiveConsentInternalDeps) *GiveConsentInternalUsecase {
	return usecase.NewGiveConsentInternalUsecase(d)
}

func NewChangeAppUsecase(d ChangeAppDeps) *ChangeAppUsecase { return usecase.NewChangeAppUsecase(d) }

func NewAddOwnerUsecase(d AddOwnerDeps) *AddOwnerUsecase { return usecase.NewAddOwnerUsecase(d) }

func NewRemoveOwnerUsecase(d RemoveOwnerDeps) *RemoveOwnerUsecase {
	return usecase.NewRemoveOwnerUsecase(d)
}

func NewChangeAPIUsecase(d ChangeAPIDeps) *ChangeAPIUsecase { return usecase.NewChangeAPIUsecase(d) }

func NewRegisterAPIUsecase(d RegisterAPIDeps) *RegisterAPIUsecase {
	return usecase.NewRegisterAPIUsecase(d)
}

func NewListAPIsUsecase(d ListAPIsDeps) *ListAPIsUsecase { return usecase.NewListAPIsUsecase(d) }

func NewGetAPIUsecase(d GetAPIDeps) *GetAPIUsecase { return usecase.NewGetAPIUsecase(d) }

func NewKeepSelfAPIInternalUsecase(d KeepSelfAPIInternalDeps) *KeepSelfAPIInternalUsecase {
	return usecase.NewKeepSelfAPIInternalUsecase(d)
}

// AuditEventOf turns an API's, an app's, a grant's or SSO settings' event into its audit record; the repository writes it with the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
