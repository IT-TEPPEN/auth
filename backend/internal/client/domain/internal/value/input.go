package value

import (
	"errors"
	"strconv"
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

// APIInput is an API as an owner of its app enters it. The identifier is not entered: it is issued
// (APIIdentifier).
type APIInput struct {
	Name        string
	Description string
	Scopes      []ScopeInput
}

type ScopeInput struct {
	Name        string
	Description string
	GrantPolicy string // after_approval if empty
}

// APIValues are the checked values of an APIInput.
type APIValues struct {
	Name        APIName
	Description Description
	Scopes      []Scope
}

// ValidateAPI checks every field and returns all violations at once, named after the request's
// fields. Scope names must not repeat.
func ValidateAPI(in APIInput) (APIValues, error) {
	var v Violations
	var out APIValues
	var err error
	out.Name, err = NewAPIName(in.Name)
	v.Add("name", err)
	out.Description, err = NewDescription(in.Description)
	v.Add("description", err)
	out.Scopes = validateScopes(&v, in.Scopes)
	if err := v.Err(); err != nil {
		return APIValues{}, err
	}
	return out, nil
}

// validateScopes adds the violations of the scopes field to v.
func validateScopes(v *Violations, in []ScopeInput) []Scope {
	if len(in) > MaxScopes {
		v.Add("scopes", &Violation{Kind: KindTooLong, Max: MaxScopes})
	}
	scopes := make([]Scope, 0, len(in))
	seen := map[string]bool{}
	for i, scope := range in {
		field := "scopes." + strconv.Itoa(i)
		name, nameErr := NewScopeName(scope.Name)
		v.Add(field+".name", nameErr)
		if nameErr == nil && seen[scope.Name] {
			v.Add(field+".name", &Violation{Kind: KindDuplicate})
		}
		seen[scope.Name] = true
		description, descriptionErr := NewDescription(scope.Description)
		v.Add(field+".description", descriptionErr)
		policy, policyErr := NewGrantPolicy(scope.GrantPolicy)
		v.Add(field+".grant_policy", policyErr)
		scopes = append(scopes, NewScope(name, description, policy))
	}
	return scopes
}

// APIChangeInput is what an owner of its app changes in an API; nil fields stay as they are.
// Scopes replace all the scopes.
type APIChangeInput struct {
	Name        *string
	Description *string
	Scopes      *[]ScopeInput
}

// APIChange are the checked values of an APIChangeInput; nil fields stay as they are.
type APIChange struct {
	Name        *APIName
	Description *Description
	Scopes      *[]Scope
}

// ValidateAPIChange checks the fields that are there, as ValidateAPI does.
func ValidateAPIChange(in APIChangeInput) (APIChange, error) {
	var v Violations
	var out APIChange
	if in.Name != nil {
		name, err := NewAPIName(*in.Name)
		v.Add("name", err)
		out.Name = &name
	}
	if in.Description != nil {
		description, err := NewDescription(*in.Description)
		v.Add("description", err)
		out.Description = &description
	}
	if in.Scopes != nil {
		scopes := validateScopes(&v, *in.Scopes)
		out.Scopes = &scopes
	}
	if err := v.Err(); err != nil {
		return APIChange{}, err
	}
	return out, nil
}
