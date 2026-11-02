package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Accounts struct{ db *database.DB }

var _ domain.Repository = (*Accounts)(nil)

func NewAccounts(db *database.DB) *Accounts { return &Accounts{db: db} }

const accountSelect = `
SELECT u.id, u.email, u.email_verified, u.password_hash, u.is_admin, u.is_locked, u.locked_at,
       p.employee_num, p.last_name, p.first_name, p.phs_number, p.organization_id
  FROM users u LEFT JOIN user_profiles p ON p.user_id = u.id `

func scanAccount(row pgx.Row) (*domain.Account, error) {
	var (
		s                                domain.AccountSnapshot
		employeeNum, lastName, firstName *string
		phs                              *string
		orgID                            *int64
	)
	err := row.Scan(&s.ID, &s.Email, &s.EmailVerified, &s.PasswordHash, &s.IsAdmin, &s.Locked, &s.LockedAt,
		&employeeNum, &lastName, &firstName, &phs, &orgID)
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
	return domain.RestoreAccount(s), nil
}

// NextID takes the next value of the users ID sequence.
func (r *Accounts) NextID(ctx context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "account.Accounts.NextID")
	var id int64
	err = r.db.Q(ctx).QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('users', 'id'))").Scan(&id)
	return domain.RestoreID(id), err
}

func (r *Accounts) FindByEmail(ctx context.Context, email string) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Accounts.FindByEmail")
	return scanAccount(r.db.Q(ctx).QueryRow(ctx, accountSelect+"WHERE u.email = $1", email))
}

func (r *Accounts) FindByID(ctx context.Context, id domain.ID) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Accounts.FindByID")
	return scanAccount(r.db.Q(ctx).QueryRow(ctx, accountSelect+"WHERE u.id = $1", id.Int64()))
}

func (r *Accounts) Create(ctx context.Context, a *domain.Account) (err error) {
	defer derrors.Wrap(&err, "account.Accounts.Create")
	s := a.Snapshot()
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := r.db.Q(ctx).Exec(ctx,
			`INSERT INTO users (id, email, email_verified, password_hash, is_admin, is_locked, locked_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			s.ID, s.Email, s.EmailVerified, s.PasswordHash, s.IsAdmin, s.Locked, s.LockedAt); err != nil {
			return uniqueError(err)
		}
		return r.saveProfile(ctx, s)
	})
}

func (r *Accounts) Update(ctx context.Context, a *domain.Account) (err error) {
	defer derrors.Wrap(&err, "account.Accounts.Update")
	s := a.Snapshot()
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := r.db.Q(ctx).Exec(ctx,
			`UPDATE users SET email_verified = $2, password_hash = $3, is_admin = $4, is_locked = $5, locked_at = $6,
			        updated_at = now()
			  WHERE id = $1`,
			s.ID, s.EmailVerified, s.PasswordHash, s.IsAdmin, s.Locked, s.LockedAt); err != nil {
			return err
		}
		return r.saveProfile(ctx, s)
	})
}

func (r *Accounts) saveProfile(ctx context.Context, s domain.AccountSnapshot) error {
	p := s.Profile
	if p == nil {
		return nil
	}
	_, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO user_profiles (user_id, employee_num, last_name, first_name, phs_number, organization_id)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id) DO UPDATE SET employee_num = EXCLUDED.employee_num, last_name = EXCLUDED.last_name,
		        first_name = EXCLUDED.first_name, phs_number = EXCLUDED.phs_number,
		        organization_id = EXCLUDED.organization_id, updated_at = now()`,
		s.ID, p.EmployeeNum, p.LastName, p.FirstName, p.PhsNumber, p.OrganizationID)
	return uniqueError(err)
}

func uniqueError(err error) error {
	switch constraint, _ := database.UniqueViolation(err); constraint {
	case "users_email_key":
		return domain.ErrDuplicateEmail
	case "user_profiles_employee_num_key":
		return domain.ErrDuplicateEmployeeNum
	}
	return err
}
