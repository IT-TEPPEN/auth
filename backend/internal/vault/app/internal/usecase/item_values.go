package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// validateItem checks every field and returns all violations at once, named after the request's
// fields. The fields must be those of the kind. The values of the secrets never appear in a violation.
func validateItem(in RegisterItemInput) (domain.ItemValues, error) {
	var v validation.Violations
	var out domain.ItemValues
	var err, kindErr error
	if out.GroupID, err = domain.NewGroupID(in.GroupID); err != nil {
		v.Add("group_id", &validation.Violation{Kind: validation.KindInvalidFormat})
	}
	out.Kind, kindErr = domain.ParseItemKind(in.Kind)
	if kindErr != nil {
		v.Add("kind", &validation.Violation{Kind: validation.KindNotOneOf})
	}
	out.Name, err = domain.NewItemName(in.Name)
	v.Add("name", err)
	out.Tags, err = domain.NewTags(in.Tags)
	v.AddAll(err)
	out.Usage, err = domain.ValidateUsage(in.Usage)
	v.AddAll(err)
	// The kind checks the fields only once they are fields at all, so that each violation is told once.
	attributes, attributesErr := domain.NewAttributes(in.Attributes)
	v.AddAll(attributesErr)
	if kindErr == nil && attributesErr == nil {
		out.Attributes, err = out.Kind.ValidateAttributes(attributes)
		v.AddAll(err)
	}
	out.Secrets, err = domain.NewSecretFields(in.Secrets)
	v.AddAll(err)
	if kindErr == nil && err == nil {
		v.AddAll(out.Kind.CheckSecrets(out.Secrets))
	}
	if in.ExpiresAt != nil {
		expiresAt := in.ExpiresAt.UTC()
		out.ExpiresAt = &expiresAt
	}
	if err := v.Err(); err != nil {
		return domain.ItemValues{}, err
	}
	return out, nil
}
