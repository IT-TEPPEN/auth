package value

import (
	"errors"
	"fmt"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func violations(err error) string {
	var invalid *validation.Error
	if !errors.As(err, &invalid) {
		return fmt.Sprintf("not a validation.Error: %v", err)
	}
	var out []string
	for _, field := range invalid.Fields {
		out = append(out, fmt.Sprintf("%s=%s/%d/%d", field.Field, field.Kind, field.Min, field.Max))
	}
	return strings.Join(out, " ")
}
