package value

import "errors"

var ErrInvalidTriState = errors.New("true・false・all のいずれかではありません")

// TriState filters a yes-or-no property: only yes, only no, or both.
type TriState struct{ name string }

var (
	Yes  = TriState{name: "true"}
	No   = TriState{name: "false"}
	Both = TriState{name: "all"}
)

// ParseTriState accepts the spellings the Python version's query parameters accept.
func ParseTriState(s string) (TriState, error) {
	for _, t := range []TriState{Yes, No, Both} {
		if t.name == s {
			return t, nil
		}
	}
	return TriState{}, ErrInvalidTriState
}

func (t TriState) String() string { return t.name }

// Matches reports whether a property with value v passes the filter.
func (t TriState) Matches(v bool) bool {
	switch t {
	case Yes:
		return v
	case No:
		return !v
	default:
		return true
	}
}

// Filter selects system users in a list. The Python version's defaults are active and not deleted.
type Filter struct {
	Owner   *AccountID
	Manager *AccountID
	Active  TriState
	Deleted TriState
}

func DefaultFilter() Filter { return Filter{Active: Yes, Deleted: No} }
