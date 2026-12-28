package value

import (
	"maps"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// TakenOutMaxAge is how long a system may keep a secret it took out (ADR-016 §8): a new version
// reaches it within this long, and the master key is not asked at every use.
const TakenOutMaxAge = 5 * time.Minute

// TakeOutCondition chooses the item to take out by its kind and some of its attributes, so that the
// system taking it out needs no item ID in its settings (ADR-016 §8).
type TakeOutCondition struct {
	kind       ItemKind
	attributes map[string]string
}

// NewTakeOutCondition refuses an empty value, and an attribute the kind does not take or a value it
// would not keep (attributes.port). The values are compared as the kind keeps them.
func NewTakeOutCondition(kind ItemKind, attributes Attributes) (TakeOutCondition, error) {
	given := attributes.Map()
	var v validation.Violations
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if given[name] == "" {
			v.Add("attributes."+name, &validation.Violation{Kind: validation.KindTooShort, Min: 1})
		}
	}
	if err := v.Err(); err != nil {
		return TakeOutCondition{}, err
	}
	if kind.TakesAnyFields() {
		return TakeOutCondition{kind: kind, attributes: given}, nil
	}
	kept, err := validateFields("attributes", kind.AttributeFields(), given, false)
	if err != nil {
		return TakeOutCondition{}, err
	}
	return TakeOutCondition{kind: kind, attributes: kept}, nil
}

// Matches says whether an item of kind with attributes has every attribute of the condition.
func (c TakeOutCondition) Matches(kind ItemKind, attributes Attributes) bool {
	if kind != c.kind {
		return false
	}
	have := attributes.Map()
	for name, value := range c.attributes {
		if have[name] != value {
			return false
		}
	}
	return true
}
