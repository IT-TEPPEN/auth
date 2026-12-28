package policy

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

var now = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

var (
	team  = value.RestoreGroupID("group-team")
	other = value.RestoreGroupID("group-other")
)

func item(id string, owner value.GroupID, host string, status value.Status, shares ...value.Share) *model.Item {
	return model.RestoreItem(model.ItemSnapshot{
		ID: value.RestoreItemID(id), GroupID: owner, Kind: value.ItemKindGeneric, Status: status, Version: 1,
		Attributes: value.RestoreAttributes(`{"host":"` + host + `"}`), CreatedAt: now, UpdatedAt: now, Shares: shares,
	})
}

func TestSelectItemToTakeOut(t *testing.T) {
	pay, _ := value.NewAttributes(map[string]string{"host": "pay"})
	condition, err := value.NewTakeOutCondition(value.ItemKindGeneric, pay)
	if err != nil {
		t.Fatal(err)
	}
	expired := now.Add(-time.Second)
	active, suspended := value.StatusActive, value.StatusSuspended
	for name, c := range map[string]struct {
		items []*model.Item
		want  string
		err   error
	}{
		"one active match": {items: []*model.Item{item("secret-a", team, "pay", active), item("secret-b", team, "stock", active)}, want: "secret-a"},
		"shared with the group": {items: []*model.Item{
			item("secret-a", other, "pay", active, value.RestoreShare(team, nil, now)),
		}, want: "secret-a"},
		"a suspended one gives way": {items: []*model.Item{item("secret-old", team, "pay", suspended), item("secret-new", team, "pay", active)}, want: "secret-new"},
		"only a suspended one":      {items: []*model.Item{item("secret-old", team, "pay", suspended)}, want: "secret-old"},
		"two active matches":        {items: []*model.Item{item("secret-a", team, "pay", active), item("secret-b", other, "pay", active, value.RestoreShare(team, nil, now))}, err: ErrItemsMatchMany},
		"another group's item":      {items: []*model.Item{item("secret-a", other, "pay", active)}, err: ErrNoItemMatches},
		"an expired share":          {items: []*model.Item{item("secret-a", other, "pay", active, value.RestoreShare(team, &expired, now))}, err: ErrNoItemMatches},
		"nothing":                   {err: ErrNoItemMatches},
	} {
		got, err := SelectItemToTakeOut(c.items, team, condition, now)
		switch {
		case c.err != nil && !errors.Is(err, c.err):
			t.Errorf("%s: err = %v", name, err)
		case c.err == nil && (err != nil || got.ID().String() != c.want):
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
}
