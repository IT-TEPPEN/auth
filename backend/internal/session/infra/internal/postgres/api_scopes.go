package postgres

import "github.com/IT-TEPPEN/auth/internal/session/domain"

// apiScopesColumn is an api_scopes column: a JSON object of each API's scopes, joined as in the scope
// parameter, by the API's ID.
type apiScopesColumn map[string]string

func newAPIScopesColumn(scopes domain.APIScopes) apiScopesColumn {
	column := apiScopesColumn{}
	for _, api := range scopes.APIs() {
		column[api.String()] = scopes.Of(api).String()
	}
	return column
}

func (c apiScopesColumn) scopes() (domain.APIScopes, error) {
	byAPI := map[domain.APIID]domain.ScopeSet{}
	for rawID, joined := range c {
		id, err := domain.NewAPIID(rawID)
		if err != nil {
			return domain.APIScopes{}, err
		}
		if byAPI[id], err = domain.ParseScopeSet(joined); err != nil {
			return domain.APIScopes{}, err
		}
	}
	return domain.NewAPIScopes(byAPI), nil
}
