package usecase

import (
	"strconv"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the account context (ADR-012).
const (
	actionSignIn     = "auth:sign_in"
	actionLock       = "users:lock"
	actionDeactivate = "users:deactivate"
	actionReactivate = "users:reactivate"
)

func userTarget(a *domain.Account) *audit.Target {
	return &audit.Target{Type: "users", ID: strconv.FormatInt(a.ID().Int64(), 10)}
}

// failureCode turns the reason stored in sign_in_attempts ("incorrect password") into a code.
func failureCode(r domain.FailureReason) string {
	return strings.ReplaceAll(r.String(), " ", "_")
}
