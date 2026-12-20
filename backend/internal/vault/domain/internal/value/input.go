package value

import (
	"strconv"
	"time"
)

// ItemInput is an item as it is registered: a person of the group, or a system, enters it.
type ItemInput struct {
	GroupID    string
	Kind       string
	Name       string
	Tags       []string
	Usage      string
	Attributes map[string]string
	Secrets    map[string]string
	// ExpiresAt is when the secret stops working, if it does (a token's expiry).
	ExpiresAt *time.Time
}

// ItemValues are the checked values of an ItemInput.
type ItemValues struct {
	GroupID    GroupID
	Kind       ItemKind
	Name       ItemName
	Tags       []Tag
	Usage      Usage
	Attributes Attributes
	Secrets    SecretFields
	ExpiresAt  *time.Time
}

// ValidateItem checks every field and returns all violations at once, named after the request's
// fields. Tags must not repeat; the fields must be those of the kind. The values of the secrets never appear in a violation.
func ValidateItem(in ItemInput) (ItemValues, error) {
	var v Violations
	var out ItemValues
	var err, kindErr error
	if out.GroupID, err = NewGroupID(in.GroupID); err != nil {
		v.Add("group_id", &Violation{Kind: KindInvalidFormat})
	}
	out.Kind, kindErr = ParseItemKind(in.Kind)
	if kindErr != nil {
		v.Add("kind", &Violation{Kind: KindNotOneOf})
	}
	out.Name, err = NewItemName(in.Name)
	v.Add("name", err)
	if len(in.Tags) > MaxTags {
		v.Add("tags", &Violation{Kind: KindTooLong, Max: MaxTags})
	}
	seen := map[string]bool{}
	for i, s := range in.Tags {
		field := "tags." + strconv.Itoa(i)
		tag, tagErr := NewTag(s)
		v.Add(field, tagErr)
		if tagErr == nil && seen[s] {
			v.Add(field, &Violation{Kind: KindDuplicate})
		}
		seen[s] = true
		out.Tags = append(out.Tags, tag)
	}
	out.Usage, err = ValidateUsage(in.Usage)
	addAll(&v, err)
	// The kind checks the fields only once they are fields at all, so that each violation is told once.
	attributes, attributesErr := NewAttributes(in.Attributes)
	addAll(&v, attributesErr)
	if kindErr == nil && attributesErr == nil {
		out.Attributes, err = out.Kind.ValidateAttributes(attributes)
		addAll(&v, err)
	}
	out.Secrets, err = NewSecretFields(in.Secrets)
	addAll(&v, err)
	if kindErr == nil && err == nil {
		addAll(&v, out.Kind.CheckSecrets(out.Secrets))
	}
	if in.ExpiresAt != nil {
		expiresAt := in.ExpiresAt.UTC()
		out.ExpiresAt = &expiresAt
	}
	if err := v.Err(); err != nil {
		return ItemValues{}, err
	}
	return out, nil
}

// addAll adds the violations of a value that names its own fields.
func addAll(v *Violations, err error) {
	if validation, ok := err.(*ValidationError); ok {
		v.fields = append(v.fields, validation.Fields...)
	}
}

// ValidateUsage reads a requested usage, naming the field usage.
func ValidateUsage(s string) (Usage, error) {
	usage, err := ParseUsage(s)
	if err != nil {
		return Usage{}, &ValidationError{Fields: []FieldViolation{{Field: "usage", Violation: Violation{Kind: KindNotOneOf}}}}
	}
	return usage, nil
}
