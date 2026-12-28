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
	FieldFormat  = value.FieldFormat
	Attributes   = value.Attributes
	SecretFields = value.SecretFields
	ItemValues   = value.ItemValues
	Share        = value.Share
	// TakeOutCondition is made with NewTakeOutCondition.
	TakeOutCondition = value.TakeOutCondition
)

const (
	ItemIDPrefix            = value.ItemIDPrefix
	ItemIDRandomLength      = value.ItemIDRandomLength
	MaxTags                 = value.MaxTags
	MaxAttributes           = value.MaxAttributes
	MaxSecretFields         = value.MaxSecretFields
	SecretsMaxBytes         = value.SecretsMaxBytes
	AttributeValueMaxLength = value.AttributeValueMaxLength
)

var (
	UsageMediated              = value.UsageMediated
	UsageSystem                = value.UsageSystem
	UsageShown                 = value.UsageShown
	StatusActive               = value.StatusActive
	StatusSuspended            = value.StatusSuspended
	ItemKindGeneric            = value.ItemKindGeneric
	DefaultExpiryNotice        = value.DefaultExpiryNotice
	ExpiryNone                 = value.ExpiryNone
	ExpiryValid                = value.ExpiryValid
	ExpiryExpiring             = value.ExpiryExpiring
	ExpiryExpired              = value.ExpiryExpired
	ErrInvalidExpiryNotice     = value.ErrInvalidExpiryNotice
	ItemKindPostgres           = value.ItemKindPostgres
	ItemKindGitLabToken        = value.ItemKindGitLabToken
	FieldFormatText            = value.FieldFormatText
	FieldFormatPort            = value.FieldFormatPort
	FieldFormatPositiveInteger = value.FieldFormatPositiveInteger
	FieldFormatURL             = value.FieldFormatURL
	FieldFormatSSHPublicKey    = value.FieldFormatSSHPublicKey
	FieldFormatSSHPrivateKey   = value.FieldFormatSSHPrivateKey
	ItemKindSSHPrivateKey      = value.ItemKindSSHPrivateKey
	ItemKindSSHPassword        = value.ItemKindSSHPassword

	ErrInvalidItemID    = value.ErrInvalidItemID
	ErrInvalidGroupID   = value.ErrInvalidGroupID
	ErrInvalidAccountID = value.ErrInvalidAccountID
	ErrUnknownUsage     = value.ErrUnknownUsage
	ErrUnknownStatus    = value.ErrUnknownStatus
	ErrUnknownItemKind  = value.ErrUnknownItemKind
)

func NewItemID(s string) (ItemID, error) { return value.NewItemID(s) }

func NewGroupID(s string) (GroupID, error) { return value.NewGroupID(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func ParseUsage(s string) (Usage, error) { return value.ParseUsage(s) }

func ParseStatus(s string) (Status, error) { return value.ParseStatus(s) }

func ParseItemKind(s string) (ItemKind, error) { return value.ParseItemKind(s) }

func ItemKinds() []ItemKind { return value.ItemKinds() }

func NewExpiryNotice(days int) (ExpiryNotice, error) { return value.NewExpiryNotice(days) }

func ValidateUsage(s string) (Usage, error) { return value.ValidateUsage(s) }

func NewSecretFields(fields map[string]string) (SecretFields, error) {
	return value.NewSecretFields(fields)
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

func RestoreShare(group GroupID, expiresAt *time.Time, createdAt time.Time) Share {
	return value.RestoreShare(group, expiresAt, createdAt)
}

// Entities (internal/model)

type (
	Item         = model.Item
	ItemSnapshot = model.ItemSnapshot

	Event          = model.Event
	ItemCreated    = model.ItemCreated
	SecretReplaced = model.SecretReplaced
	ItemChanged    = model.ItemChanged
	ItemSuspended  = model.ItemSuspended
	ItemResumed    = model.ItemResumed
	ItemDeleted    = model.ItemDeleted
	ItemShared     = model.ItemShared
	ItemUnshared   = model.ItemUnshared
)

var (
	ErrItemNotFound      = model.ErrItemNotFound
	ErrDuplicateItemID   = model.ErrDuplicateItemID
	ErrDuplicateItemName = model.ErrDuplicateItemName
	ErrAlreadyExpired    = model.ErrAlreadyExpired
	ErrMissingValues     = model.ErrMissingValues
	ErrItemChanged       = model.ErrItemChanged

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
