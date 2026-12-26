package value

import (
	"strconv"
	"time"
)

// ItemValues are the checked values of an item as it is registered.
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

// NewTags reads the tags field: at most MaxTags, none repeated.
func NewTags(in []string) ([]Tag, error) {
	var v Violations
	if len(in) > MaxTags {
		v.Add("tags", &Violation{Kind: KindTooLong, Max: MaxTags})
	}
	var tags []Tag
	seen := map[string]bool{}
	for i, s := range in {
		field := "tags." + strconv.Itoa(i)
		tag, err := NewTag(s)
		v.Add(field, err)
		if err == nil && seen[s] {
			v.Add(field, &Violation{Kind: KindDuplicate})
		}
		seen[s] = true
		tags = append(tags, tag)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	return tags, nil
}

// ValidateUsage reads a requested usage, naming the field usage.
func ValidateUsage(s string) (Usage, error) {
	usage, err := ParseUsage(s)
	if err != nil {
		return Usage{}, &ValidationError{Fields: []FieldViolation{{Field: "usage", Violation: Violation{Kind: KindNotOneOf}}}}
	}
	return usage, nil
}
