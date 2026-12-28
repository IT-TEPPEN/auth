package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// TakeOutItemUsecase: a system user takes out the secret of an item its group may use
// (POST /api/v3/secrets/{id}/take-out, ADR-016 §8). The token has been checked for secrets:read.
// Every take-out is recorded with the version; a secret goes out only once its record is written.
type TakeOutItemUsecase struct{ deps TakeOutItemDeps }

type TakeOutItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
	AuditLogPort   port.AuditLogPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type TakeOutItemInput struct {
	Actor  principal.Principal
	ItemID string // from the path
}

type TakeOutItemOutput struct {
	Item   *domain.Item
	Secret domain.SecretFields // of the item's version
	// MaxAge is how long the caller may keep the secret.
	MaxAge time.Duration
}

func NewTakeOutItemUsecase(deps TakeOutItemDeps) *TakeOutItemUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &TakeOutItemUsecase{deps: deps}
}

func (u *TakeOutItemUsecase) Run(ctx context.Context, in TakeOutItemInput) (_ TakeOutItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.TakeOutItemUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return TakeOutItemOutput{}, domain.ErrItemNotFound
	}
	item, err := u.deps.ItemRepository.Find(ctx, id)
	if err != nil {
		return TakeOutItemOutput{}, err
	}
	if item == nil {
		return TakeOutItemOutput{}, domain.ErrItemNotFound
	}
	group, err := groupOfSystemUser(ctx, u.deps.GroupPort, in.Actor)
	if err != nil {
		return TakeOutItemOutput{}, err
	}
	return takeOut(ctx, u.deps.ItemRepository, u.deps.AuditLogPort, in.Actor, group, item, u.deps.Now())
}

// takeOut is the part of every take-out once the item is chosen: the checks, then the secret
// after its record. group is nil for an actor that may use no group's items.
func takeOut(ctx context.Context, items domain.ItemRepository, auditLog port.AuditLogPort, actor principal.Principal,
	group *domain.GroupID, item *domain.Item, now time.Time) (TakeOutItemOutput, error) {
	id := item.ID()
	if group == nil || !item.UsableIn(*group, now) {
		return TakeOutItemOutput{}, audit.Deny(ErrNotAllowedTakeOut, actionTakeOut, itemTarget(id))
	}
	if item.Status() != domain.StatusActive {
		return TakeOutItemOutput{}, audit.Deny(ErrNotAllowedTakeOutSuspended, actionTakeOut, itemTarget(id))
	}
	secret, err := items.OpenSecret(ctx, id, item.Version())
	if err != nil {
		return TakeOutItemOutput{}, err
	}
	err = auditLog.Record(ctx, audit.Event{
		Actor: actor.Audit(), Action: actionTakeOut, Target: itemTarget(id), Result: audit.Success,
		Details: map[string]any{"version": item.Version(), "group_id": group.String()},
	})
	if err != nil {
		return TakeOutItemOutput{}, err
	}
	return TakeOutItemOutput{Item: item, Secret: secret, MaxAge: domain.TakenOutMaxAge}, nil
}

// groupOf is nil for an actor that is no system user, or one in no group.
func groupOfSystemUser(ctx context.Context, groups port.GroupPort, actor principal.Principal) (*domain.GroupID, error) {
	if !actor.IsSystemUser() {
		return nil, nil
	}
	id, found, err := groups.GroupOfSystemUser(ctx, actor.ID())
	if err != nil || !found {
		return nil, err
	}
	group, err := domain.NewGroupID(id)
	if err != nil {
		return nil, err
	}
	return &group, nil
}
