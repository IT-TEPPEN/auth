package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// PostgresConsentRepository stores consents in consents.
type PostgresConsentRepository struct {
	db       *database.DB
	recorder audit.Recorder[domain.Event]
}

var _ domain.ConsentRepository = (*PostgresConsentRepository)(nil)

func NewPostgresConsentRepository(db *database.DB, auditLog audit.Log) *PostgresConsentRepository {
	return &PostgresConsentRepository{db: db, recorder: audit.NewRecorder(auditLog, app.AuditEventOf)}
}

const selectConsent = `SELECT scopes, offline_access_given_at, updated_at FROM consents WHERE app_id = $1 AND user_id = $2`

func (r *PostgresConsentRepository) Find(ctx context.Context, id domain.ConsentID) (_ *domain.Consent, err error) {
	defer derrors.Wrap(&err, "client.PostgresConsentRepository.Find")
	consent, _, err := r.find(ctx, selectConsent, id)
	return consent, err
}

// errConsentCreated: another request stored the person's first consent meanwhile; Update tries
// again and then locks that row.
var errConsentCreated = errors.New("consent created meanwhile")

func (r *PostgresConsentRepository) Update(ctx context.Context, id domain.ConsentID, change func(*domain.Consent)) (err error) {
	defer derrors.Wrap(&err, "client.PostgresConsentRepository.Update")
	err = r.update(ctx, id, change)
	if errors.Is(err, errConsentCreated) {
		err = r.update(ctx, id, change)
	}
	return err
}

func (r *PostgresConsentRepository) update(ctx context.Context, id domain.ConsentID, change func(*domain.Consent)) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		consent, stored, err := r.find(ctx, selectConsent+` FOR UPDATE`, id)
		if err != nil {
			return err
		}
		change(consent)
		if len(consent.Events()) == 0 {
			return nil
		}
		scopes := scopeStrings(consent.Scopes())
		if consent.IsEmpty() {
			_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM consents WHERE app_id = $1 AND user_id = $2`, id.App().String(), id.Account().Int64())
		} else if stored {
			_, err = r.db.Q(ctx).Exec(ctx, `
				UPDATE consents SET scopes = $3, offline_access_given_at = $4, updated_at = $5 WHERE app_id = $1 AND user_id = $2`,
				id.App().String(), id.Account().Int64(), scopes, nullTime(consent.OfflineAccessGivenAt()), consent.UpdatedAt())
		} else {
			_, err = r.db.Q(ctx).Exec(ctx, `
				INSERT INTO consents (app_id, user_id, scopes, offline_access_given_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
				id.App().String(), id.Account().Int64(), scopes, nullTime(consent.OfflineAccessGivenAt()), consent.UpdatedAt())
			if constraint, ok := database.UniqueViolation(err); ok && constraint == "consents_pkey" {
				return errConsentCreated
			}
		}
		if err != nil {
			return err
		}
		return r.recorder.Record(ctx, consent.Events()...)
	})
}

func (r *PostgresConsentRepository) ListByAccount(ctx context.Context, account domain.AccountID) (_ []*domain.Consent, err error) {
	defer derrors.Wrap(&err, "client.PostgresConsentRepository.ListByAccount")
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT app_id, scopes, offline_access_given_at, updated_at FROM consents WHERE user_id = $1 ORDER BY app_id`, account.Int64())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Consent, error) {
		var (
			app     string
			scopes  []string
			offline *time.Time
			updated time.Time
		)
		if err := row.Scan(&app, &scopes, &offline, &updated); err != nil {
			return nil, err
		}
		id, err := domain.NewConsentID(domain.RestoreAppID(app), account)
		if err != nil {
			return nil, err
		}
		return restoreConsent(id, scopes, offline, updated), nil
	})
}

// find reports whether the consent is stored; one that is not is domain.NoConsent.
func (r *PostgresConsentRepository) find(ctx context.Context, sql string, id domain.ConsentID) (*domain.Consent, bool, error) {
	var (
		scopes  []string
		offline *time.Time
		updated time.Time
	)
	err := r.db.Q(ctx).QueryRow(ctx, sql, id.App().String(), id.Account().Int64()).Scan(&scopes, &offline, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NoConsent(id), false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return restoreConsent(id, scopes, offline, updated), true, nil
}

func restoreConsent(id domain.ConsentID, scopes []string, offline *time.Time, updated time.Time) *domain.Consent {
	s := domain.ConsentSnapshot{ID: id, UpdatedAt: updated}
	if offline != nil {
		s.OfflineAccessGivenAt = *offline
	}
	for _, name := range scopes {
		s.Scopes = append(s.Scopes, domain.RestoreScopeName(name))
	}
	return domain.RestoreConsent(s)
}

func scopeStrings(scopes []domain.ScopeName) []string {
	names := make([]string, len(scopes))
	for i, s := range scopes {
		names[i] = s.String()
	}
	return names
}
