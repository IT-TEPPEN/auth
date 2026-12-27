package usecase

// Operation is something this app's API does for the holder of an access token. The scope that
// allows it has the name of its audit log action.
type Operation struct{ action string }

var (
	ReadUsers         = Operation{actionReadUsers}
	ReadOrganizations = Operation{actionReadOrganizations}
	ReadSites         = Operation{actionReadSites}
)

func (o Operation) Scope() string { return o.action }
