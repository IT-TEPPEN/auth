package value

import "time"

// StandardAccessToken is what a standard-format access token says (ADR-020 §3, RFC 9068). It is a
// value: it never changes after issue, ends at its expiry and is not stored, so it lives here
// rather than in model even though it carries an ID (jti).
type StandardAccessToken struct {
	subject   TokenSubject
	client    ClientID
	audience  ResourceAudience
	scopes    ScopeSet
	id        TokenID
	issuedAt  time.Time
	expiresAt time.Time
}

// StandardAccessTokenClaims is used both to issue a token and to read a verified one, so that the
// same rules hold on both sides.
type StandardAccessTokenClaims struct {
	Subject  TokenSubject
	Client   ClientID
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
	// For client_credentials the client is its own subject (RFC 9068 §2.2); a token naming one
	// client as the subject and another as client_id would be read back as a user.
	if c, ok := in.Subject.ClientID(); ok && c != in.Client {
		return StandardAccessToken{}, ErrInvalidStandardAccessToken
	}
	issuedAt := in.IssuedAt.Truncate(time.Second).UTC()
	return StandardAccessToken{
		subject: in.Subject, client: in.Client, audience: in.Audience, scopes: in.Scopes, id: in.ID,
		issuedAt: issuedAt, expiresAt: issuedAt.Add(in.Lifetime.Duration()),
	}, nil
}

func (t StandardAccessToken) Subject() TokenSubject      { return t.subject }
func (t StandardAccessToken) Client() ClientID           { return t.client }
func (t StandardAccessToken) Audience() ResourceAudience { return t.audience }
func (t StandardAccessToken) Scopes() ScopeSet           { return t.scopes }
func (t StandardAccessToken) JWTID() TokenID             { return t.id }
func (t StandardAccessToken) IssuedAt() time.Time        { return t.issuedAt }
func (t StandardAccessToken) ExpiresAt() time.Time       { return t.expiresAt }

func (t StandardAccessToken) HasScope(s Scope) bool { return t.scopes.Contains(s) }

func (t StandardAccessToken) IsZero() bool { return t.id.IsZero() }
