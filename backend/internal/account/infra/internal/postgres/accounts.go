package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/accountstatus"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type PostgresAccountRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var _ domain.AccountRepository = (*PostgresAccountRepository)(nil)

func NewPostgresAccountRepository(db *database.DB, auditLog AuditLogWriter) *PostgresAccountRepository {
	return &PostgresAccountRepository{db: db, auditLog: auditLog}
}

const accountSelect = `
SELECT u.id, u.email, u.email_verified, u.password_hash, u.is_admin, u.is_locked, u.locked_at, u.deactivated_at, u.deleted_at,
       p.employee_num, p.last_name, p.first_name, p.phs_number, p.organization_id,
       c.code, c.failed_count, c.expires_at,
       (SELECT json_agg(json_build_object('digest', t.token_hash, 'purpose', t.purpose, 'expires_at', t.expires_at))
          FROM password_tokens t WHERE t.user_id = u.id)
  FROM users u LEFT JOIN user_profiles p ON p.user_id = u.id LEFT JOIN email_verification_codes c ON c.user_id = u.id `

func scanAccount(row pgx.Row) (*domain.Account, error) {
	var (
		s                                domain.AccountSnapshot
		employeeNum, lastName, firstName *string
		phs                              *string
		orgID                            *int64
		code                             *string
		failedCount                      *int
		codeExpiresAt                    *time.Time
		links                            []byte
	)
	err := row.Scan(&s.ID, &s.Email, &s.EmailVerified, &s.PasswordHash, &s.IsAdmin, &s.Locked, &s.LockedAt, &s.DeactivatedAt, &s.DeletedAt,
		&employeeNum, &lastName, &firstName, &phs, &orgID, &code, &failedCount, &codeExpiresAt, &links)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if employeeNum != nil {
		s.Profile = &domain.ProfileSnapshot{
			EmployeeNum: *employeeNum, LastName: *lastName, FirstName: *firstName, PhsNumber: phs, OrganizationID: orgID,
		}
	}
	if code != nil {
		s.VerificationCode = &domain.VerificationCodeSnapshot{Code: *code, FailedCount: *failedCount, ExpiresAt: *codeExpiresAt}
	}
	if links != nil {
		var rows []struct {
			Digest    string    `json:"digest"`
			Purpose   string    `json:"purpose"`
			ExpiresAt time.Time `json:"expires_at"`
		}
		if err := json.Unmarshal(links, &rows); err != nil {
			return nil, err
		}
		for _, l := range rows {
			s.PasswordLinks = append(s.PasswordLinks, domain.PasswordLinkSnapshot{Digest: l.Digest, Purpose: l.Purpose, ExpiresAt: l.ExpiresAt})
		}
	}
	return domain.RestoreAccount(s), nil
}

// NextID takes the next value of the users ID sequence.
func (r *PostgresAccountRepository) NextID(ctx context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.NextID")
	var id int64
	err = r.db.Q(ctx).QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('users', 'id'))").Scan(&id)
	return domain.RestoreID(id), err
}

func (r *PostgresAccountRepository) FindByEmail(ctx context.Context, email string) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.FindByEmail")
	return scanAccount(r.db.Q(ctx).QueryRow(ctx, accountSelect+"WHERE lower(u.email) = lower($1) AND u.deleted_at IS NULL", email))
}

func (r *PostgresAccountRepository) FindByPasswordLink(ctx context.Context, secret domain.TokenSecret) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.FindByPasswordLink")
	return scanAccount(r.db.Q(ctx).QueryRow(ctx,
		accountSelect+"WHERE u.id = (SELECT user_id FROM password_tokens WHERE token_hash = $1)", secret.Digest().String()))
}

func (r *PostgresAccountRepository) FindByID(ctx context.Context, id domain.ID) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.FindByID")
	return scanAccount(r.db.Q(ctx).QueryRow(ctx, accountSelect+"WHERE u.id = $1", id.Int64()))
}

func (r *PostgresAccountRepository) List(ctx context.Context, f domain.UserFilter) (_ []*domain.Account, err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.List")
	where := []string{"true"}
	if !f.WithoutProfile {
		where = append(where, "p.user_id IS NOT NULL")
	}
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if len(f.IDs) > 0 {
		ids := make([]int64, len(f.IDs))
		for i, id := range f.IDs {
			ids[i] = id.Int64()
		}
		where = append(where, "u.id = ANY("+arg(ids)+")")
	}
	if f.Email != nil {
		where = append(where, "lower(u.email) = lower("+arg(*f.Email)+")")
	}
	if f.OrganizationID != nil {
		where = append(where, "p.organization_id = "+arg(f.OrganizationID.Int64()))
	}
	if f.OnlyUnassigned {
		where = append(where, "p.organization_id IS NULL")
	}
	if f.ExcludeEmail != nil {
		where = append(where, "lower(u.email) <> lower("+arg(*f.ExcludeEmail)+")")
	}
	switch {
	case f.Status == nil:
	case *f.Status == domain.StatusActive:
		where = append(where, "u.deactivated_at IS NULL AND u.deleted_at IS NULL")
	case *f.Status == domain.StatusDeactivated:
		where = append(where, "u.deactivated_at IS NOT NULL AND u.deleted_at IS NULL")
	case *f.Status == domain.StatusDeleted:
		where = append(where, "u.deleted_at IS NOT NULL")
	default:
		return nil, domain.ErrInvalidAccountStatus
	}
	rows, err := r.db.Q(ctx).Query(ctx, accountSelect+"WHERE "+strings.Join(where, " AND ")+" ORDER BY u.id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var accounts []*domain.Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (r *PostgresAccountRepository) Create(ctx context.Context, a *domain.Account) (err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.Create")
	s := a.Snapshot()
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := r.db.Q(ctx).Exec(ctx,
			`INSERT INTO users (id, email, email_verified, password_hash, is_admin, is_locked, locked_at, deactivated_at, deleted_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			s.ID, s.Email, s.EmailVerified, s.PasswordHash, s.IsAdmin, s.Locked, s.LockedAt, s.DeactivatedAt, s.DeletedAt); err != nil {
			return uniqueError(err)
		}
		if err := r.saveProfile(ctx, s); err != nil {
			return err
		}
		return r.recordEvents(ctx, a)
	})
}

// errStatusChanged: a mistake in the code, which no request reaches.
var errStatusChanged = errors.New("アカウントの状態は、UpdateStatus で変えてください")

func (r *PostgresAccountRepository) Update(ctx context.Context, id domain.ID, change func(context.Context, *domain.Account) error) (err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		return r.update(ctx, id, func(ctx context.Context, a *domain.Account) error {
			before := a.Status()
			if err := change(ctx, a); err != nil {
				return err
			}
			if a.Status() != before {
				return errStatusChanged
			}
			return nil
		})
	})
}

func (r *PostgresAccountRepository) UpdateStatus(ctx context.Context, id domain.ID, change func(context.Context, *domain.Account) error) (err error) {
	defer derrors.Wrap(&err, "account.PostgresAccountRepository.UpdateStatus")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := accountstatus.Claim(ctx, r.db); err != nil {
			return err
		}
		return r.update(ctx, id, change)
	})
}

func (r *PostgresAccountRepository) update(ctx context.Context, id domain.ID, change func(context.Context, *domain.Account) error) error {
	// The account is read after the lock, by a second statement: one statement that locks the users
	// row would keep the profile it read before waiting.
	tag, err := r.db.Q(ctx).Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, id.Int64())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrAccountNotFound
	}
	a, err := scanAccount(r.db.Q(ctx).QueryRow(ctx, accountSelect+"WHERE u.id = $1", id.Int64()))
	if err != nil {
		return err
	}
	loaded := accountRow(a)
	if err := change(ctx, a); err != nil {
		return err
	}
	// Events about the account's links and code leave its row as it was; apply writes them.
	if !reflect.DeepEqual(accountRow(a), loaded) {
		if err := r.save(ctx, a); err != nil {
			return err
		}
	}
	return r.recordEvents(ctx, a)
}

// recordEvents writes what the account's events change outside its rows, and their audit records.
func (r *PostgresAccountRepository) recordEvents(ctx context.Context, a *domain.Account) error {
	for _, event := range a.Events() {
		if err := r.apply(ctx, a.ID(), event); err != nil {
			return err
		}
		auditEvent, err := app.AuditEventOf(event)
		if err != nil {
			return err
		}
		if err := r.auditLog.Record(ctx, auditEvent); err != nil {
			return err
		}
	}
	return nil
}

// accountRow is what save writes: the account without its verification code and links.
func accountRow(a *domain.Account) domain.AccountSnapshot {
	s := a.Snapshot()
	s.VerificationCode = nil
	s.PasswordLinks = nil
	return s
}

// apply writes what an event changes outside the users and user_profiles rows.
func (r *PostgresAccountRepository) apply(ctx context.Context, account domain.ID, event domain.Event) error {
	switch e := event.(type) {
	case domain.Deleted:
		return deleteLinksAndCode(ctx, r.db, account)
	case domain.CreatedByAdmin:
		return insertPasswordToken(ctx, r.db, account, e.Link)
	case domain.PasswordResetLinkIssued:
		return insertPasswordToken(ctx, r.db, account, e.Link)
	case domain.PasswordLinkOpened:
		if err := deletePasswordToken(ctx, r.db, e.Used); err != nil {
			return err
		}
		return insertPasswordToken(ctx, r.db, account, e.Next)
	case domain.PasswordReset:
		return deletePasswordToken(ctx, r.db, e.Link)
	case domain.VerificationCodeReplaced:
		return saveVerificationCode(ctx, r.db, account, e.Code)
	case domain.EmailVerificationFailed:
		if e.Code == nil {
			return nil
		}
		return saveVerificationCode(ctx, r.db, account, *e.Code)
	}
	return nil
}

func (r *PostgresAccountRepository) save(ctx context.Context, a *domain.Account) error {
	s := a.Snapshot()
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := r.db.Q(ctx).Exec(ctx,
			`UPDATE users SET email_verified = $2, password_hash = $3, is_admin = $4, is_locked = $5, locked_at = $6,
			        deactivated_at = $7, deleted_at = $8, updated_at = now()
			  WHERE id = $1`,
			s.ID, s.EmailVerified, s.PasswordHash, s.IsAdmin, s.Locked, s.LockedAt, s.DeactivatedAt, s.DeletedAt); err != nil {
			return err
		}
		return r.saveProfile(ctx, s)
	})
}

func (r *PostgresAccountRepository) saveProfile(ctx context.Context, s domain.AccountSnapshot) error {
	p := s.Profile
	if p == nil {
		return nil
	}
	_, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO user_profiles (user_id, employee_num, last_name, first_name, phs_number, organization_id, deleted_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id) DO UPDATE SET employee_num = EXCLUDED.employee_num, last_name = EXCLUDED.last_name,
		        first_name = EXCLUDED.first_name, phs_number = EXCLUDED.phs_number,
		        organization_id = EXCLUDED.organization_id, deleted_at = EXCLUDED.deleted_at, updated_at = now()`,
		s.ID, p.EmployeeNum, p.LastName, p.FirstName, p.PhsNumber, p.OrganizationID, s.DeletedAt)
	return uniqueError(err)
}

func uniqueError(err error) error {
	switch constraint, _ := database.UniqueViolation(err); constraint {
	case "users_email_lower_key":
		return domain.ErrDuplicateEmail
	case "user_profiles_employee_num_key":
		return domain.ErrDuplicateEmployeeNum
	}
	return err
}
