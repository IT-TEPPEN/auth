package value

import "time"

// StandardAccessToken is what a standard-format access token says (ADR-020 §3, RFC 9068). It is a
// value: it never changes after issue, ends at its expiry and is not stored, so it lives here
// rather than in model even though it carries an ID (jti).
type StandardAccessToken struct {
	subject   TokenSubject
	client    ClientID
	actors    ActorChain
	audience  ResourceAudience
	scopes    ScopeSet
	id        TokenID
	issuedAt  time.Time
	expiresAt time.Time
}

// StandardAccessTokenClaims is used both to issue a token and to read a verified one, so that the
// same rules hold on both sides.
type StandardAccessTokenClaims struct {
	Subject TokenSubject
	Client  ClientID
	// Actors is empty, or begins with Client.
	Actors   ActorChain
	Audience ResourceAudience
	// Scopes may be empty.
	Scopes   ScopeSet
	ID       TokenID
	IssuedAt time.Time
	Lifetime AccessTokenLifetime
}

// NewStandardAccessToken keeps IssuedAt to the second, as iat and exp are.
func NewStandardAccessToken(in StandardAccessTokenClaims) (StandardAccessToken, error) {
	if in.Subject.IsZero() || in.Client.IsZero() || in.Audience.IsZero() || in.ID.IsZero() ||
		in.IssuedAt.IsZero() || in.Lifetime.IsZero() {
		return StandardAccessToken{}, ErrInvalidStandardAccessToken
	}
	if !in.Actors.IsEmpty() && in.Actors.Clients()[0] != in.Client {
		return StandardAccessToken{}, ErrInvalidActorChain
	}
	issuedAt := in.IssuedAt.Truncate(time.Second).UTC()
	return StandardAccessToken{
		subject: in.Subject, client: in.Client, actors: in.Actors, audience: in.Audience, scopes: in.Scopes, id: in.ID,
		issuedAt: issuedAt, expiresAt: issuedAt.Add(in.Lifetime.Duration()),
	}, nil
}

func (t StandardAccessToken) Subject() TokenSubject      { return t.subject }
func (t StandardAccessToken) Client() ClientID           { return t.client }
func (t StandardAccessToken) Actors() ActorChain         { return t.actors }
func (t StandardAccessToken) Audience() ResourceAudience { return t.audience }
func (t StandardAccessToken) Scopes() ScopeSet           { return t.scopes }
func (t StandardAccessToken) JWTID() TokenID             { return t.id }
func (t StandardAccessToken) IssuedAt() time.Time        { return t.issuedAt }
func (t StandardAccessToken) ExpiresAt() time.Time       { return t.expiresAt }

// ActorsAt is the chain once next, the app the token was sent to, calls another app for the person. It
// is ErrTooManyActors if that is one app too many.
func (t StandardAccessToken) ActorsAt(next ClientID) (ActorChain, error) {
	before := t.actors.Clients()
	if len(before) == 0 {
		before = []ClientID{t.client}
	}
	return NewActorChain(append([]ClientID{next}, before...)...)
}

func (t StandardAccessToken) HasScope(s Scope) bool { return t.scopes.Contains(s) }

func (t StandardAccessToken) IsZero() bool { return t.id.IsZero() }
