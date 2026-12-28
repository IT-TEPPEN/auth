package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// AlertExpiringItemsInternalUsecase: once a day, every item in use whose secret is expiring or has expired
// is alerted, until it gets a new secret (ADR-016 §9). Every server runs it; only one alerts each day.
// A suspended item is not alerted: it is not used.
type AlertExpiringItemsInternalUsecase struct {
	deps AlertExpiringItemsInternalDeps
}

type AlertExpiringItemsInternalDeps struct {
	ItemRepository   domain.ItemRepository
	ExpiryNoticePort port.ExpiryNoticePort
	ExpiryAlertPort  port.ExpiryAlertPort
	DailyJobPort     port.DailyJobPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewAlertExpiringItemsInternalUsecase(deps AlertExpiringItemsInternalDeps) *AlertExpiringItemsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AlertExpiringItemsInternalUsecase{deps: deps}
}

func (u *AlertExpiringItemsInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "vault.AlertExpiringItemsInternalUsecase.Run")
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
