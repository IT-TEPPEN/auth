// Package policy holds vault rules that do not fit in a single item.
// It may import only value and model.
package policy

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

var (
	ErrNoItemMatches  = errors.New("条件に合う秘密の項目がありません")
	ErrItemsMatchMany = errors.New("条件に合う秘密の項目が 2 つ以上あります")
)

// SelectItemToTakeOut chooses, among the items group may use at now, the one condition matches.
// A suspended item is chosen only when no active one matches, so that a suspended item gives way to
// the active one that replaces it, yet the refusal still says it is suspended; of several, the first.
func SelectItemToTakeOut(items []*model.Item, group value.GroupID, condition value.TakeOutCondition, now time.Time) (*model.Item, error) {
	var active, suspended []*model.Item
	for _, item := range items {
		if !item.UsableIn(group, now) || !condition.Matches(item.Kind(), item.Attributes()) {
			continue
		}
		if item.Status() == value.StatusActive {
			active = append(active, item)
		} else {
			suspended = append(suspended, item)
		}
	}
	switch {
	case len(active) == 1:
		return active[0], nil
	case len(active) > 1:
		return nil, ErrItemsMatchMany
	case len(suspended) > 0:
		return suspended[0], nil
	}
	return nil, ErrNoItemMatches
}
