package handler

import "github.com/IT-TEPPEN/auth/internal/session/app"

type describedAPIBody struct {
	ID     string               `json:"id"`
	Name   string               `json:"name"`
	Scopes []describedScopeBody `json:"scopes"`
}

type describedScopeBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func describedAPIBodies(apis []app.DescribedAPI) []describedAPIBody {
	bodies := make([]describedAPIBody, len(apis))
	for i, a := range apis {
		bodies[i] = describedAPIBody{ID: a.ID, Name: a.Name, Scopes: make([]describedScopeBody, len(a.Scopes))}
		for j, s := range a.Scopes {
			bodies[i].Scopes[j] = describedScopeBody{Name: s.Name, Description: s.Description}
		}
	}
	return bodies
}
