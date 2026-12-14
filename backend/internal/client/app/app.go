// Package app is the public entry point of the client context's application layer.
package app

import (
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

	KeepSelfAPIUsecase = usecase.KeepSelfAPIUsecase
	KeepSelfAPIDeps    = usecase.KeepSelfAPIDeps
	KeepSelfAPIInput   = usecase.KeepSelfAPIInput

	RegisterAPIUsecase = usecase.RegisterAPIUsecase
	RegisterAPIDeps    = usecase.RegisterAPIDeps
	RegisterAPIInput   = usecase.RegisterAPIInput
	RegisterAPIOutput  = usecase.RegisterAPIOutput
)

type (
	ChangeAPIUsecase = usecase.ChangeAPIUsecase
	ChangeAPIDeps    = usecase.ChangeAPIDeps
	ChangeAPIInput   = usecase.ChangeAPIInput
	ChangeAPIOutput  = usecase.ChangeAPIOutput
)

var (
	ErrNotAllowedRegisterAPI = usecase.ErrNotAllowedRegisterAPI
	ErrNotAllowedChangeAPI   = usecase.ErrNotAllowedChangeAPI
)

func NewChangeAPIUsecase(d ChangeAPIDeps) *ChangeAPIUsecase { return usecase.NewChangeAPIUsecase(d) }

func NewRegisterAPIUsecase(d RegisterAPIDeps) *RegisterAPIUsecase {
	return usecase.NewRegisterAPIUsecase(d)
}

func NewListAPIsUsecase(d ListAPIsDeps) *ListAPIsUsecase { return usecase.NewListAPIsUsecase(d) }

func NewGetAPIUsecase(d GetAPIDeps) *GetAPIUsecase { return usecase.NewGetAPIUsecase(d) }

func NewKeepSelfAPIUsecase(d KeepSelfAPIDeps) *KeepSelfAPIUsecase {
	return usecase.NewKeepSelfAPIUsecase(d)
}

// AuditEventOf turns an API's event into its audit record; the repository writes it with the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
