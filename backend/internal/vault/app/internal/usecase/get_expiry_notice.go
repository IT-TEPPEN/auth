package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// GetExpiryNoticeUsecase: the answers about items tell whether each is expiring, by the notice this
// gives (ADR-016 §9).
type GetExpiryNoticeUsecase struct{ deps GetExpiryNoticeDeps }

type GetExpiryNoticeDeps struct {
	ExpiryNoticePort port.ExpiryNoticePort
}

type GetExpiryNoticeOutput struct {
	Notice domain.ExpiryNotice
}

func NewGetExpiryNoticeUsecase(deps GetExpiryNoticeDeps) *GetExpiryNoticeUsecase {
	return &GetExpiryNoticeUsecase{deps: deps}
}

func (u *GetExpiryNoticeUsecase) Run(ctx context.Context) (_ GetExpiryNoticeOutput, err error) {
	defer derrors.Wrap(&err, "vault.GetExpiryNoticeUsecase.Run")
	notice, err := u.deps.ExpiryNoticePort.ExpiryNotice(ctx)
	return GetExpiryNoticeOutput{Notice: notice}, err
}
