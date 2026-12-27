package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// AlertExpiringItemsUsecase: once a day, every item in use whose secret is expiring or has expired
// is alerted, until it gets a new secret (ADR-016 §9). Every server runs it; only one alerts each day.
// A suspended item is not alerted: it is not used.
type AlertExpiringItemsUsecase struct{ deps AlertExpiringItemsDeps }

type AlertExpiringItemsDeps struct {
	ItemRepository   domain.ItemRepository
	ExpiryNoticePort port.ExpiryNoticePort
	ExpiryAlertPort  port.ExpiryAlertPort
	DailyJobPort     port.DailyJobPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewAlertExpiringItemsUsecase(deps AlertExpiringItemsDeps) *AlertExpiringItemsUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AlertExpiringItemsUsecase{deps: deps}
}

func (u *AlertExpiringItemsUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "vault.AlertExpiringItemsUsecase.Run")
	now := u.deps.Now()
	return u.deps.DailyJobPort.RunOnce(ctx, "alert-expiring-items", now, func(ctx context.Context) error {
		notice, err := u.deps.ExpiryNoticePort.ExpiryNotice(ctx)
		if err != nil {
			return err
		}
		items, err := u.deps.ItemRepository.List(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			state := notice.StateOf(item.ExpiresAt(), now)
			if item.Status() != domain.StatusActive || (state != domain.ExpiryExpiring && state != domain.ExpiryExpired) {
				continue
			}
			if err := u.deps.ExpiryAlertPort.Alert(ctx, item, state); err != nil {
				return err
			}
		}
		return nil
	})
}
