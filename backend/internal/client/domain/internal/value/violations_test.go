package value

import (
	"errors"
	"fmt"
	"strings"
)

func violations(err error) string {
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		return fmt.Sprintf("not a ValidationError: %v", err)
	}
	var out []string
	for _, field := range invalid.Fields {
		out = append(out, fmt.Sprintf("%s=%s/%d/%d", field.Field, field.Kind, field.Min, field.Max))
	}
	return strings.Join(out, " ")
}
