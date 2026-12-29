package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

const (
	postgresPasswordLength = 40
	rotationTimeout        = 30 * time.Second
)

// RotateSecretUsecase: a member of the owning group has the auth app replace the secret with one it
// makes, downstream and in the item (POST /api/v3/secrets/{id}/rotate, ADR-016 §9).
//
// The new secret is stored before downstream is changed, so it is never lost: rotating again after a
// failure takes the same one.
type RotateSecretUsecase struct{ deps RotateSecretDeps }

type RotateSecretDeps struct {
	ItemRepository       domain.ItemRepository
	GroupPort            GroupPort
	PostgresPasswordPort PostgresPasswordPort
	AuditLogPort         AuditLogPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RotateSecretInput struct {
	Actor  principal.Principal
	ItemID string // from the path
}

type RotateSecretOutput struct {
	Item *domain.Item
}

func NewRotateSecretUsecase(deps RotateSecretDeps) *RotateSecretUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RotateSecretUsecase{deps: deps}
}

func (u *RotateSecretUsecase) Run(ctx context.Context, in RotateSecretInput) (_ RotateSecretOutput, err error) {
	defer derrors.Wrap(&err, "vault.RotateSecretUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return RotateSecretOutput{}, domain.ErrItemNotFound
	}
	item, err := u.deps.ItemRepository.Find(ctx, id)
	if err != nil {
		return RotateSecretOutput{}, err
	}
	if item == nil {
		return RotateSecretOutput{}, domain.ErrItemNotFound
	}
	by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, Member, ErrNotAllowedReplaceSecret, actionRotateSecret)
	if err != nil {
		return RotateSecretOutput{}, err
	}
	if err := item.CheckRotatable(); err != nil {
		return RotateSecretOutput{}, err
	}
	user, err := domain.NewPostgresUser(item.Kind(), item.Attributes())
	if err != nil {
		return RotateSecretOutput{}, err
	}
	current, err := u.deps.ItemRepository.OpenSecret(ctx, id, item.Version())
	if err != nil {
		return RotateSecretOutput{}, err
	}
	next, err := u.prepare(ctx, item)
	if err != nil {
		return RotateSecretOutput{}, err
	}

	// A caller that goes away neither stops the change halfway nor keeps it out of the audit log.
	ctx = context.WithoutCancel(ctx)
	rotating, cancel := context.WithTimeout(ctx, rotationTimeout)
	defer cancel()
	expiresAt, err := u.changePassword(rotating, user, current, next)
	if err != nil {
		return RotateSecretOutput{}, errors.Join(fmt.Errorf("%w: %w", ErrNotRotated, err), u.recordFailure(ctx, by, item, user, reasonOf(err)))
	}
	rotated, err := u.store(ctx, by, item, user, next, expiresAt)
	if err != nil {
		return RotateSecretOutput{}, errors.Join(err, u.recordFailure(ctx, by, item, user, "not_stored"))
	}
	return RotateSecretOutput{Item: rotated}, nil
}

// prepare returns the secret to change to, stored: the one of a rotation that stopped, if any.
func (u *RotateSecretUsecase) prepare(ctx context.Context, item *domain.Item) (domain.SecretFields, error) {
	password, err := secret.RandomString(postgresPasswordLength)
	if err != nil {
		return domain.SecretFields{}, err
	}
	made, err := domain.NewPostgresPassword(password)
	if err != nil {
		return domain.SecretFields{}, err
	}
	if err := u.deps.ItemRepository.PrepareSecret(ctx, item, made); err != nil {
		return domain.SecretFields{}, err
	}
	return u.deps.ItemRepository.OpenSecret(ctx, item.ID(), item.Version()+1)
}

// changePassword succeeds only once the user has signed in with next, and returns when next stops
// working.
func (u *RotateSecretUsecase) changePassword(ctx context.Context, user domain.PostgresUser, current, next domain.SecretFields) (*time.Time, error) {
	// Refused, the current password may have been changed to next by a rotation that stopped.
	err := u.deps.PostgresPasswordPort.ChangePassword(ctx, user, current, next)
	if err != nil && !errors.Is(err, ErrDownstreamSignInRefused) {
		return nil, err
	}
	return u.deps.PostgresPasswordPort.PasswordExpiresAt(ctx, user, next)
}

// store puts next in the item, over whatever changed it meanwhile: next is what downstream takes.
func (u *RotateSecretUsecase) store(ctx context.Context, by domain.AccountID, started *domain.Item, user domain.PostgresUser,
	next domain.SecretFields, expiresAt *time.Time) (stored *domain.Item, err error) {
	put := func(ctx context.Context, item *domain.Item) error {
		stored = item
		if item.Version() != started.Version() {
			current, err := u.deps.ItemRepository.OpenSecret(ctx, item.ID(), item.Version())
			if err != nil {
				return err
			}
			// Another rotation at the same time took the same prepared secret and stored it.
			if current == next {
				return nil
			}
		}
		return item.Rotate(by, next, expiresAt, user.Address(), u.deps.Now())
	}
	for range 3 {
		if err = u.deps.ItemRepository.Update(ctx, started.ID(), put); !errors.Is(err, domain.ErrItemChanged) {
			break
		}
	}
	return stored, err
}

func reasonOf(err error) string {
	switch {
	case errors.Is(err, ErrDownstreamUnreachable):
		return "unreachable"
	case errors.Is(err, ErrDownstreamSignInRefused):
		return "sign_in_refused"
	}
	return "change_refused"
}

func (u *RotateSecretUsecase) recordFailure(ctx context.Context, by domain.AccountID, item *domain.Item, user domain.PostgresUser, reason string) error {
	return u.deps.AuditLogPort.Record(ctx, audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: actionRotateSecret, Target: itemTarget(item.ID()), Result: audit.Failure, Reason: reason,
		Details: map[string]any{"downstream": user.Address()},
	})
}
