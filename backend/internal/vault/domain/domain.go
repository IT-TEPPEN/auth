// Package domain is the public entry point of the vault context's domain layer: the items that hold
// secrets for a group (ADR-016).
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/policy"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

// Value objects (internal/value)

type (
	ItemID       = value.ItemID
	AccountID    = value.AccountID
	GroupID      = value.GroupID
	ItemName     = value.ItemName
	Tag          = value.Tag
	Usage        = value.Usage
	Status       = value.Status
	ItemKind     = value.ItemKind
	ExpiryNotice = value.ExpiryNotice
	ExpiryState  = value.ExpiryState
	KindField    = value.KindField
	Attributes   = value.Attributes
	SecretFields = value.SecretFields
	ItemValues   = value.ItemValues
	Share        = value.Share
	// TakeOutCondition is made with NewTakeOutCondition.
	TakeOutCondition = value.TakeOutCondition
	PostgresUser     = value.PostgresUser
	RotationInterval = value.RotationInterval
)

const (
	ItemIDPrefix            = value.ItemIDPrefix
	ItemIDRandomLength      = value.ItemIDRandomLength
	SecretsMaxBytes         = value.SecretsMaxBytes
	AttributeValueMaxLength = value.AttributeValueMaxLength
)

var (
	UsageSystem              = value.UsageSystem
	UsageShown               = value.UsageShown
	StatusActive             = value.StatusActive
	StatusSuspended          = value.StatusSuspended
	ItemKindGeneric          = value.ItemKindGeneric
	DefaultExpiryNotice      = value.DefaultExpiryNotice
	ExpiryExpiring           = value.ExpiryExpiring
	ExpiryExpired            = value.ExpiryExpired
	ItemKindPostgres         = value.ItemKindPostgres
	FieldFormatSSHPublicKey  = value.FieldFormatSSHPublicKey
	FieldFormatSSHPrivateKey = value.FieldFormatSSHPrivateKey
)

func NewItemID(s string) (ItemID, error) { return value.NewItemID(s) }

func NewGroupID(s string) (GroupID, error) { return value.NewGroupID(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func ParseUsage(s string) (Usage, error) { return value.ParseUsage(s) }

func ParseStatus(s string) (Status, error) { return value.ParseStatus(s) }

func ParseItemKind(s string) (ItemKind, error) { return value.ParseItemKind(s) }

func ItemKinds() []ItemKind { return value.ItemKinds() }

func ValidateUsage(s string) (Usage, error) { return value.ValidateUsage(s) }

func NewSecretFields(fields map[string]string) (SecretFields, error) {
	return value.NewSecretFields(fields)
}

// NewRotationInterval returns a *validation.Error that names the days field.
func NewRotationInterval(days int) (RotationInterval, error) { return value.NewRotationInterval(days) }

func NewPostgresUser(kind ItemKind, attributes Attributes) (PostgresUser, error) {
	return value.NewPostgresUser(kind, attributes)
}

func NewPostgresPassword(password string) (SecretFields, error) {
	return value.NewPostgresPassword(password)
}

func NewItemName(s string) (ItemName, error) { return value.NewItemName(s) }

// NewTags returns a *validation.Error that names the tags field.
func NewTags(tags []string) ([]Tag, error) { return value.NewTags(tags) }

// NewAttributes returns a *validation.Error that names the attributes field.
func NewAttributes(fields map[string]string) (Attributes, error) { return value.NewAttributes(fields) }

func Tags(tags []Tag) []string { return value.Tags(tags) }

// NewTakeOutCondition returns a *validation.Error that names the attributes field.
func NewTakeOutCondition(kind ItemKind, attributes Attributes) (TakeOutCondition, error) {
	return value.NewTakeOutCondition(kind, attributes)
}

// Restore... skip validation; only this context's domain and infra may call them (checked by archtest).

func RestoreItemID(s string) ItemID { return value.RestoreItemID(s) }

func RestoreGroupID(s string) GroupID { return value.RestoreGroupID(s) }

func RestoreItemName(s string) ItemName { return value.RestoreItemName(s) }

func RestoreTag(s string) Tag { return value.RestoreTag(s) }

func RestoreAttributes(encoded string) Attributes { return value.RestoreAttributes(encoded) }

func RestoreSecretFields(encoded []byte) SecretFields { return value.RestoreSecretFields(encoded) }

func RestoreRotationInterval(days *int) RotationInterval { return value.RestoreRotationInterval(days) }

func RestoreShare(group GroupID, expiresAt *time.Time, createdAt time.Time) Share {
	return value.RestoreShare(group, expiresAt, createdAt)
}

// Entities (internal/model)

type (
	Item         = model.Item
	ItemSnapshot = model.ItemSnapshot

	Event                   = model.Event
	ItemCreated             = model.ItemCreated
	SecretReplaced          = model.SecretReplaced
	SecretRotated           = model.SecretRotated
	RotationFailed          = model.RotationFailed
	RotationIntervalChanged = model.RotationIntervalChanged
	ItemChanged             = model.ItemChanged
	ItemSuspended           = model.ItemSuspended
	ItemResumed             = model.ItemResumed
	ItemDeleted             = model.ItemDeleted
	ItemShared              = model.ItemShared
	ItemUnshared            = model.ItemUnshared
)

var (
	ErrItemNotFound      = model.ErrItemNotFound
	ErrDuplicateItemID   = model.ErrDuplicateItemID
	ErrDuplicateItemName = model.ErrDuplicateItemName
	ErrAlreadyExpired    = model.ErrAlreadyExpired
	ErrItemChanged       = model.ErrItemChanged
	ErrNotRotatable      = model.ErrNotRotatable
	ErrItemSuspended     = model.ErrItemSuspended

	ErrShareWithOwner      = model.ErrShareWithOwner
	ErrShareAlreadyExpired = value.ErrShareAlreadyExpired
	ErrShareNotFound       = model.ErrShareNotFound
)

func NewItem(id ItemID, values ItemValues, by AccountID, now time.Time) (*Item, error) {
	return model.NewItem(id, values, by, now)
}

func RestoreItem(s ItemSnapshot) *Item { return model.RestoreItem(s) }

// Repositories (internal/repository)

type ItemRepository = repository.ItemRepository

const TakenOutMaxAge = value.TakenOutMaxAge

// Domain rules (internal/policy)

var (
	ErrNoItemMatches  = policy.ErrNoItemMatches
	ErrItemsMatchMany = policy.ErrItemsMatchMany
)

func SelectItemToTakeOut(items []*Item, group GroupID, condition TakeOutCondition, now time.Time) (*Item, error) {
	return policy.SelectItemToTakeOut(items, group, condition, now)
}
