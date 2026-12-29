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

// PostgresConsentRepository stores consents in consents, with the auth app's own scopes, and other
// APIs' scopes in consent_api_scopes.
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
		var own, apis, names []string
		for _, s := range consent.Scopes() {
			if s.API() == domain.SelfAPIID {
				own = append(own, s.Name().String())
			} else {
				apis, names = append(apis, s.API().String()), append(names, s.Name().String())
			}
		}
		if own == nil {
			own = []string{} // the column is NOT NULL
		}
		if consent.IsEmpty() {
			_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM consents WHERE app_id = $1 AND user_id = $2`, id.App().String(), id.Account().Int64())
		} else if stored {
			_, err = r.db.Q(ctx).Exec(ctx, `
				UPDATE consents SET scopes = $3, offline_access_given_at = $4, updated_at = $5 WHERE app_id = $1 AND user_id = $2`,
				id.App().String(), id.Account().Int64(), own, nullTime(consent.OfflineAccessGivenAt()), consent.UpdatedAt())
		} else {
			_, err = r.db.Q(ctx).Exec(ctx, `
				INSERT INTO consents (app_id, user_id, scopes, offline_access_given_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
				id.App().String(), id.Account().Int64(), own, nullTime(consent.OfflineAccessGivenAt()), consent.UpdatedAt())
			if constraint, ok := database.UniqueViolation(err); ok && constraint == "consents_pkey" {
				return errConsentCreated
			}
		}
		if err != nil {
			return err
		}
		// Scopes are only added; taking them back deletes the consent, and these with it.
		if len(apis) > 0 {
			if _, err := r.db.Q(ctx).Exec(ctx, `
				INSERT INTO consent_api_scopes (app_id, user_id, api_id, scope)
				SELECT $1, $2, api_id, scope FROM unnest($3::text[], $4::text[]) AS s (api_id, scope)
				ON CONFLICT DO NOTHING`, id.App().String(), id.Account().Int64(), apis, names); err != nil {
				return err
			}
		}
		return r.recorder.Record(ctx, consent.Events()...)
	})
}

func (r *PostgresConsentRepository) ListByAccount(ctx context.Context, account domain.AccountID) (_ []*domain.Consent, err error) {
	defer derrors.Wrap(&err, "client.PostgresConsentRepository.ListByAccount")
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT app_id, scopes, offline_access_given_at, updated_at,
		       ARRAY(SELECT api_id FROM consent_api_scopes s WHERE s.app_id = c.app_id AND s.user_id = c.user_id ORDER BY api_id, scope),
		       ARRAY(SELECT scope FROM consent_api_scopes s WHERE s.app_id = c.app_id AND s.user_id = c.user_id ORDER BY api_id, scope)
		  FROM consents c WHERE user_id = $1 ORDER BY app_id`, account.Int64())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Consent, error) {
		var (
			app         string
			own         []string
			offline     *time.Time
			updated     time.Time
			apis, names []string
		)
		if err := row.Scan(&app, &own, &offline, &updated, &apis, &names); err != nil {
			return nil, err
		}
		id, err := domain.NewConsentID(domain.RestoreAppID(app), account)
		if err != nil {
			return nil, err
		}
		return restoreConsent(id, own, apis, names, offline, updated), nil
	})
}

// find reports whether the consent is stored; one that is not is domain.NoConsent.
func (r *PostgresConsentRepository) find(ctx context.Context, sql string, id domain.ConsentID) (*domain.Consent, bool, error) {
	var (
		own         []string
		offline     *time.Time
		updated     time.Time
		apis, names []string
	)
	err := r.db.Q(ctx).QueryRow(ctx, sql, id.App().String(), id.Account().Int64()).Scan(&own, &offline, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NoConsent(id), false, nil
	}
	if err != nil {
		return nil, false, err
	}
	// Read once the consent is locked: one query for both would miss what the lock waited for.
	if err := r.db.Q(ctx).QueryRow(ctx, `
		SELECT ARRAY(SELECT api_id FROM consent_api_scopes WHERE app_id = $1 AND user_id = $2 ORDER BY api_id, scope),
		       ARRAY(SELECT scope FROM consent_api_scopes WHERE app_id = $1 AND user_id = $2 ORDER BY api_id, scope)`,
		id.App().String(), id.Account().Int64()).Scan(&apis, &names); err != nil {
		return nil, false, err
	}
	return restoreConsent(id, own, apis, names, offline, updated), true, nil
}

// restoreConsent: apis[i] and names[i] are one scope of another app's API.
func restoreConsent(id domain.ConsentID, own, apis, names []string, offline *time.Time, updated time.Time) *domain.Consent {
	s := domain.ConsentSnapshot{ID: id, UpdatedAt: updated}
	if offline != nil {
		s.OfflineAccessGivenAt = *offline
	}
	for _, name := range own {
		s.Scopes = append(s.Scopes, domain.RestoreAPIScope(domain.SelfAPIID.String(), name))
	}
	for i := range apis {
		s.Scopes = append(s.Scopes, domain.RestoreAPIScope(apis[i], names[i]))
	}
	return domain.RestoreConsent(s)
}
