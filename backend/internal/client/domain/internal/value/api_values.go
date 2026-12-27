package value

import (
	"errors"
)

var ErrInvalidAccountID = errors.New("アカウントの ID が正しくありません")

// AccountID refers to an account of the account context: who changed an API or an app, and the
// owners of an app.
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccountID(v int64) AccountID { return AccountID{value: v} }

func (id AccountID) Int64() int64 { return id.value }

func (id AccountID) IsZero() bool { return id.value <= 0 }

// MaxScopes per API keeps a token's scope short enough to read.
const MaxScopes = 100

// APIValues are the checked values of an API as an owner of its app enters it. The identifier is
// not entered: it is issued (APIIdentifier).
type APIValues struct {
	Name        APIName
	Description Description
	Scopes      []Scope
}

// APIChange are the checked values an owner of its app changes in an API; nil fields stay as they
// are. Scopes replace all the scopes.
type APIChange struct {
	Name        *APIName
	Description *Description
	Scopes      *[]Scope
}
