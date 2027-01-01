package app

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// RotateDueItemsInternalUsecase: once a day, the auth app rotates the secrets whose interval has passed
// (ADR-016 §9). One that fails is alerted and tried again the next day.
type RotateDueItemsInternalUsecase struct{ deps RotateDueItemsInternalDeps }

type RotateDueItemsInternalDeps struct {
	ItemRepository       domain.ItemRepository
	PostgresPasswordPort PostgresPasswordPort
	AuditLogPort         AuditLogPort
	RotationAlertPort    RotationAlertPort
	DailyJobPort         DailyJobPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewRotateDueItemsInternalUsecase(deps RotateDueItemsInternalDeps) *RotateDueItemsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RotateDueItemsInternalUsecase{deps: deps}
}

func (u *RotateDueItemsInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "vault.RotateDueItemsInternalUsecase.Run")
	return u.deps.DailyJobPort.RunOnce(ctx, "rotate-due-items", u.deps.Now(), func(ctx context.Context) error {
		items, err := u.deps.ItemRepository.List(ctx)
		if err != nil {
			return err
		}
		var alerts error
		for _, listed := range items {
			// A server that stops leaves the rest to the next run.
			if err := ctx.Err(); err != nil {
				return err
			}
			if !listed.RotationDue(u.deps.Now()) {
				continue
			}
			if err := u.rotate(ctx, listed.ID()); err != nil {
				alerts = errors.Join(alerts, u.deps.RotationAlertPort.Alert(ctx, listed, err))
			}
		}
		return alerts
	})
}

// rotate reads the item again: it may have changed while the ones before it were rotated.
func (u *RotateDueItemsInternalUsecase) rotate(ctx context.Context, id domain.ItemID) error {
	item, err := u.deps.ItemRepository.Find(ctx, id)
	if err != nil || item == nil || !item.RotationDue(u.deps.Now()) {
		return err
	}
	var itself domain.AccountID // no person
	_, err = rotation{
		items: u.deps.ItemRepository, passwords: u.deps.PostgresPasswordPort, auditLog: u.deps.AuditLogPort, now: u.deps.Now,
	}.run(ctx, itself, item)
	return err
}
