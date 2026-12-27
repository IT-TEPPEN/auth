package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrClientSecretNotFound = errors.New("指定された client_secret はありません")
	// ErrPublicClientSecret: a public app keeps no client_secret (ADR-010 §1.1).
	ErrPublicClientSecret = errors.New("public のアプリは client_secret を持てません")
	// ErrTooManyClientSecrets: two are enough to replace one without stopping the app.
	ErrTooManyClientSecrets = errors.New("client_secret が多すぎます")
)

// MaxClientSecrets counts the client_secrets that have not expired.
const MaxClientSecrets = 5

// ClientSecret is what a confidential app sends with its client_id to trade a code for tokens. It
// belongs to the SSOSettings aggregate and is changed only through it. Only the hash of its value
// is kept.
type ClientSecret struct {
	id        value.ClientSecretID
	name      value.ClientSecretName
	hash      value.ClientSecretHash
	active    bool
	createdBy value.AccountID
	createdAt time.Time
	expiresAt time.Time
}

type ClientSecretSnapshot struct {
	ID        value.ClientSecretID
	Name      value.ClientSecretName
	Hash      value.ClientSecretHash
	Active    bool
	CreatedBy value.AccountID
	CreatedAt time.Time
	ExpiresAt time.Time
}

func restoreClientSecret(s ClientSecretSnapshot) *ClientSecret {
	return &ClientSecret{
		id: s.ID, name: s.Name, hash: s.Hash, active: s.Active,
		createdBy: s.CreatedBy, createdAt: s.CreatedAt, expiresAt: s.ExpiresAt,
	}
}

func (c *ClientSecret) ID() value.ClientSecretID { return c.id }

func (c *ClientSecret) Name() value.ClientSecretName { return c.name }

func (c *ClientSecret) Hash() value.ClientSecretHash { return c.hash }

// IsActive is false while an owner has turned it off; it does not say whether it has expired.
func (c *ClientSecret) IsActive() bool { return c.active }

func (c *ClientSecret) CreatedBy() value.AccountID { return c.createdBy }

func (c *ClientSecret) CreatedAt() time.Time { return c.createdAt }

func (c *ClientSecret) ExpiresAt() time.Time { return c.expiresAt }

func (c *ClientSecret) IsExpired(now time.Time) bool { return !now.Before(c.expiresAt) }
