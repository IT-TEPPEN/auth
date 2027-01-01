package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

const (
	postgresPasswordLength = 40
	rotationTimeout        = 30 * time.Second
)

// rotation is the part of every rotation once it is allowed. The new secret is stored before downstream
// is changed, so it is never lost: rotating again after a failure takes the same one.
type rotation struct {
	items     domain.ItemRepository
	passwords PostgresPasswordPort
	auditLog  AuditLogPort
	now       func() time.Time
}

// run returns the item after the rotation. by is zero when the auth app rotates by itself.
func (r rotation) run(ctx context.Context, by domain.AccountID, item *domain.Item) (*domain.Item, error) {
	user, err := domain.NewPostgresUser(item.Kind(), item.Attributes())
	if err != nil {
		return nil, err
	}
	current, err := r.items.OpenSecret(ctx, item.ID(), item.Version())
	if err != nil {
		return nil, err
	}
	next, err := r.prepare(ctx, item)
	if err != nil {
		return nil, err
	}

	// A caller that goes away neither stops the change halfway nor keeps it out of the audit log.
	ctx = context.WithoutCancel(ctx)
	rotating, cancel := context.WithTimeout(ctx, rotationTimeout)
	defer cancel()
	expiresAt, err := r.changePassword(rotating, user, current, next)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%w: %w", ErrNotRotated, err), r.recordFailure(ctx, by, item, user, reasonOf(err)))
	}
	rotated, err := r.store(ctx, by, item, user, next, expiresAt)
	if err != nil {
		return nil, errors.Join(err, r.recordFailure(ctx, by, item, user, "not_stored"))
	}
	return rotated, nil
}

// prepare returns the secret to change to, stored: the one of a rotation that stopped, if any.
func (r rotation) prepare(ctx context.Context, item *domain.Item) (domain.SecretFields, error) {
	password, err := secret.RandomString(postgresPasswordLength)
	if err != nil {
		return domain.SecretFields{}, err
	}
	made, err := domain.NewPostgresPassword(password)
	if err != nil {
		return domain.SecretFields{}, err
	}
	if err := r.items.PrepareSecret(ctx, item, made); err != nil {
		return domain.SecretFields{}, err
	}
	return r.items.OpenSecret(ctx, item.ID(), item.Version()+1)
}

// changePassword succeeds only once the user has signed in with next, and returns when next stops
// working.
func (r rotation) changePassword(ctx context.Context, user domain.PostgresUser, current, next domain.SecretFields) (*time.Time, error) {
	// Refused, the current password may have been changed to next by a rotation that stopped.
	err := r.passwords.ChangePassword(ctx, user, current, next)
	if err != nil && !errors.Is(err, ErrDownstreamSignInRefused) {
		return nil, err
	}
	return r.passwords.PasswordExpiresAt(ctx, user, next)
}

// store puts next in the item, over whatever changed it meanwhile: next is what downstream takes.
func (r rotation) store(ctx context.Context, by domain.AccountID, started *domain.Item, user domain.PostgresUser,
	next domain.SecretFields, expiresAt *time.Time) (stored *domain.Item, err error) {
	put := func(ctx context.Context, item *domain.Item) error {
		stored = item
		if item.Version() != started.Version() {
			current, err := r.items.OpenSecret(ctx, item.ID(), item.Version())
			if err != nil {
				return err
			}
			// Another rotation at the same time took the same prepared secret and stored it.
			if current == next {
				return nil
			}
		}
		return item.Rotate(by, next, expiresAt, user.Address(), r.now())
	}
	err = r.update(ctx, started.ID(), put)
	return stored, err
}

// update tries again when another request changed the item meanwhile.
func (r rotation) update(ctx context.Context, id domain.ItemID, change func(context.Context, *domain.Item) error) (err error) {
	for range 3 {
		if err = r.items.Update(ctx, id, change); !errors.Is(err, domain.ErrItemChanged) {
			break
		}
	}
	return err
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

// recordFailure keeps the failure in the item with its audit record, or only the record if the item
// cannot be changed, e.g. because it was deleted.
func (r rotation) recordFailure(ctx context.Context, by domain.AccountID, item *domain.Item, user domain.PostgresUser, reason string) error {
	err := r.update(ctx, item.ID(), func(_ context.Context, item *domain.Item) error {
		item.FailRotation(by, user.Address(), reason, r.now())
		return nil
	})
	if err == nil {
		return nil
	}
	event, err := AuditEventOf(domain.RotationFailed{By: by, Item: item.ID(), Downstream: user.Address(), Reason: reason})
	if err != nil {
		return err
	}
	return r.auditLog.Record(ctx, event)
}
