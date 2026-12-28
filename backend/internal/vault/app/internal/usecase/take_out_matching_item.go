package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// TakeOutMatchingItemUsecase: a system user takes out the secret of the item, among those its group
// may use, that the kind and attributes choose (POST /api/v3/secrets/take-out, ADR-016 §8). It
// refuses with domain.ErrNoItemMatches or domain.ErrItemsMatchMany, which name no item.
type TakeOutMatchingItemUsecase struct{ deps TakeOutMatchingItemDeps }

type TakeOutMatchingItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
	AuditLogPort   port.AuditLogPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type TakeOutMatchingItemInput struct {
	Actor      principal.Principal
	Kind       string
	Attributes map[string]string
}

type TakeOutMatchingItemOutput = TakeOutItemOutput

func NewTakeOutMatchingItemUsecase(deps TakeOutMatchingItemDeps) *TakeOutMatchingItemUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &TakeOutMatchingItemUsecase{deps: deps}
}

func (u *TakeOutMatchingItemUsecase) Run(ctx context.Context, in TakeOutMatchingItemInput) (_ TakeOutMatchingItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.TakeOutMatchingItemUsecase.Run")
	condition, err := takeOutCondition(in)
	if err != nil {
		return TakeOutMatchingItemOutput{}, err
	}
	group, err := groupOfSystemUser(ctx, u.deps.GroupPort, in.Actor)
	if err != nil {
		return TakeOutMatchingItemOutput{}, err
	}
	if group == nil {
		return TakeOutMatchingItemOutput{}, audit.Deny(ErrNotAllowedTakeOut, actionTakeOut, nil)
	}
	items, err := u.deps.ItemRepository.ListOwnedOrSharedWith(ctx, []domain.GroupID{*group})
	if err != nil {
		return TakeOutMatchingItemOutput{}, err
	}
	now := u.deps.Now()
	item, err := domain.SelectItemToTakeOut(items, *group, condition, now)
	if err != nil {
		return TakeOutMatchingItemOutput{}, err
	}
	return takeOut(ctx, u.deps.ItemRepository, u.deps.AuditLogPort, in.Actor, group, item, now)
}

func takeOutCondition(in TakeOutMatchingItemInput) (domain.TakeOutCondition, error) {
	var v validation.Violations
	kind, kindErr := domain.ParseItemKind(in.Kind)
	if kindErr != nil {
		v.Add("kind", &validation.Violation{Kind: validation.KindNotOneOf})
	}
	attributes, err := domain.NewAttributes(in.Attributes)
	v.AddAll(err)
	if err := v.Err(); err != nil {
		return domain.TakeOutCondition{}, err
	}
	return domain.NewTakeOutCondition(kind, attributes)
}
