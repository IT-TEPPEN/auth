// Package port defines the ports of the vault use cases (implemented through cmd/server by the group
// context).
package port

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// GroupRole is how a person is in a group (ADR-022 §3).
type GroupRole int

const (
	NotInGroup GroupRole = iota
	Member
	// Manager is a member who manages the group.
	Manager
)

// GroupPort reads the group context: vault does not keep who is in which group (ADR-016 §1).
type GroupPort interface {
	// RoleOf tells how the account is in the group. found is false if the group does not exist.
	RoleOf(ctx context.Context, groupID string, accountID int64) (role GroupRole, found bool, err error)
	// GroupsOf returns the groups the account is a member of, managers included.
	GroupsOf(ctx context.Context, accountID int64) ([]string, error)
	// GroupOfSystemUser returns the group the system user is in (one at most); found is false if
	// it is in none.
	GroupOfSystemUser(ctx context.Context, systemUserID string) (groupID string, found bool, err error)
}

// AuditLogPort records what changes nothing stored, such as taking out a secret.
type AuditLogPort interface {
	Record(ctx context.Context, e audit.Event) error
}

var (
	ErrNotSSHKey         = errors.New("SSH の鍵として読めません")
	ErrPassphraseMissing = errors.New("秘密鍵にパスフレーズが掛かっています")
	ErrWrongPassphrase   = errors.New("パスフレーズで秘密鍵を開けません")
)

// SSHKeyCheckerPort reads SSH keys, only to tell whether they can be used: the keys it opens are
// thrown away.
type SSHKeyCheckerPort interface {
	// CheckPublicKey returns ErrNotSSHKey if publicKey ("ssh-ed25519 AAAA...") is not a public key.
	CheckPublicKey(ctx context.Context, publicKey string) error
	// CheckPrivateKey returns ErrNotSSHKey, or for a key with a passphrase ErrPassphraseMissing when
	// passphrase is empty and ErrWrongPassphrase when it does not open the key. A passphrase given
	// for a key without one is not used.
	CheckPrivateKey(ctx context.Context, privateKey, passphrase string) error
}

// ExpiryNoticePort tells how long before its secret expires an item is told to be expiring
// (ADR-016 §9). It is a port so that administrators can later set it.
type ExpiryNoticePort interface {
	ExpiryNotice(ctx context.Context) (domain.ExpiryNotice, error)
}

// ExpiryAlertPort writes, for the alarms (ADR-012 §6), that an item's secret is expiring or has
// expired. The secret is never written.
type ExpiryAlertPort interface {
	Alert(ctx context.Context, item *domain.Item, state domain.ExpiryState) error
}

// DailyJobPort runs a job on one server at a time, once on each day (UTC): on the other servers, and
// later on that day, it does nothing (ADR-016 §9).
type DailyJobPort interface {
	RunOnce(ctx context.Context, job string, now time.Time, run func(ctx context.Context) error) error
}
