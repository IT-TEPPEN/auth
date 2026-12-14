package value

import (
	"errors"
	"strconv"
)

var ErrInvalidAccountID = errors.New("アカウントの ID が正しくありません")

// AccountID refers to an account of the account context: who changed an API.
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

func (id AccountID) Int64() int64 { return id.value }

func (id AccountID) IsZero() bool { return id.value <= 0 }

// MaxScopes per API keeps a token's scope short enough to read.
const MaxScopes = 100

// APIInput is an API as an administrator enters it.
type APIInput struct {
	Identifier  string
	Name        string
	Description string
	Scopes      []ScopeInput
}

type ScopeInput struct {
	Name        string
	Description string
}

// APIValues are the checked values of an APIInput.
type APIValues struct {
	Identifier  Identifier
	Name        APIName
	Description Description
	Scopes      []Scope
}

// ValidateAPI checks every field and returns all violations at once, named after the request's
// fields. Scope names must not repeat.
func ValidateAPI(in APIInput, schemes Schemes) (APIValues, error) {
	var v Violations
	var out APIValues
	var err error
	out.Identifier, err = NewIdentifier(in.Identifier, schemes)
	v.Add("identifier", err)
	out.Name, err = NewAPIName(in.Name)
	v.Add("name", err)
	out.Description, err = NewDescription(in.Description)
	v.Add("description", err)
	if len(in.Scopes) > MaxScopes {
		v.Add("scopes", &Violation{Kind: KindTooLong, Max: MaxScopes})
	}
	seen := map[string]bool{}
	for i, scope := range in.Scopes {
		field := "scopes." + strconv.Itoa(i)
		name, nameErr := NewScopeName(scope.Name)
		v.Add(field+".name", nameErr)
		if nameErr == nil && seen[scope.Name] {
			v.Add(field+".name", &Violation{Kind: KindDuplicate})
		}
		seen[scope.Name] = true
		description, descriptionErr := NewDescription(scope.Description)
		v.Add(field+".description", descriptionErr)
		out.Scopes = append(out.Scopes, NewScope(name, description))
	}
	if err := v.Err(); err != nil {
		return APIValues{}, err
	}
	return out, nil
}
