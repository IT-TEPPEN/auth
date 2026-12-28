package usecase

// Operation is something this app's API does for the holder of an access token: the scope allows it,
// and a refusal is recorded as the action.
type Operation struct{ scope, action string }

var (
	ReadUsers         = Operation{scope: actionReadUsers, action: actionReadUsers}
	ReadOrganizations = Operation{scope: actionReadOrganizations, action: actionReadOrganizations}
	ReadSites         = Operation{scope: actionReadSites, action: actionReadSites}
	// TakeOutSecrets, of the secrets service's API: the audit log tells taking out apart from reading
	// an item without its secret (ADR-016 §10).
	TakeOutSecrets = Operation{scope: "secrets:read", action: actionTakeOutSecrets}
)

func (o Operation) Scope() string { return o.scope }
