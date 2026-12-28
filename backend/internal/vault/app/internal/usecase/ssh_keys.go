package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// checkSSHKeys has the SSH keys of an item read, those its kind holds in fields of an SSH key
// format; it names the field of each one that cannot be used, as the domain names its violations.
// attributes is nil when only the secret changes.
func checkSSHKeys(ctx context.Context, checker port.SSHKeyCheckerPort, kind domain.ItemKind, attributes map[string]string, secrets domain.SecretFields) error {
	var violations []validation.FieldViolation
	add := func(field string, kind validation.Kind) {
		violations = append(violations, validation.FieldViolation{Field: field, Violation: validation.Violation{Kind: kind, Min: 1}})
	}
	for _, field := range kind.AttributeFields() {
		if value := attributes[field.Name()]; field.Format() == domain.FieldFormatSSHPublicKey && value != "" {
			if err := checker.CheckPublicKey(ctx, value); err != nil {
				add("attributes."+field.Name(), validation.KindInvalidFormat)
			}
		}
	}
	revealed := secrets.Reveal()
	for _, field := range kind.SecretFields() {
		value := revealed[field.Name()]
		if field.Format() != domain.FieldFormatSSHPrivateKey || value == "" {
			continue
		}
		switch err := checker.CheckPrivateKey(ctx, value, revealed[field.Passphrase()]); {
		case errors.Is(err, port.ErrPassphraseMissing):
			add("secrets."+field.Passphrase(), validation.KindTooShort)
		case errors.Is(err, port.ErrWrongPassphrase):
			add("secrets."+field.Passphrase(), validation.KindInvalidFormat)
		case err != nil:
			add("secrets."+field.Name(), validation.KindInvalidFormat)
		}
	}
	if len(violations) > 0 {
		return &validation.Error{Fields: violations}
	}
	return nil
}
