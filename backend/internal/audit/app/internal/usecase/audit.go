package usecase

// Audit log actions of the audit context (ADR-012).
const (
	// actionList is recorded only when refused: viewing the list is not recorded.
	actionList   = "audit_events:list"
	actionExport = "audit_events:export"
)
