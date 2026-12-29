package teppenauth

import (
	"context"
	"net/http"
)

// Who makes a request that Auth let in: a Person or a SystemUser.
type Who interface{ isWho() }

// HandlerFor is an http.HandlerFunc that is given who makes the request.
type HandlerFor[W Who] func(who W, w http.ResponseWriter, r *http.Request)

// Person: whether they use this app themselves or another app calls it for them.
type Person struct {
	ID int64
	// ClientID is the app that calls for them; "" if they use this app themselves. So is JTI, the ID of
	// its token for the audit log.
	ClientID string
	Scopes   []string
	JTI      string
	// Profile is nil unless they use this app themselves.
	Profile *Profile

	tokenFor func(context.Context, OtherAPI) (string, error)
}

// TokenFor returns the token to call api with as this person. Auth.Refuse answers its error.
func (p Person) TokenFor(ctx context.Context, api OtherAPI) (string, error) {
	return p.tokenFor(ctx, api)
}

// SystemUser is one of another app, which calls for nobody.
type SystemUser struct {
	ID       string
	ClientID string
	Scopes   []string
	JTI      string
}

func (Person) isWho()     {}
func (SystemUser) isWho() {}
