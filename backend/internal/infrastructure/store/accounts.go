package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
	"github.com/IT-TEPPEN/auth/internal/domain/session"
)

// Accounts は account.Repository と session.Subjects の実装（users と user_profiles）。
type Accounts struct{ db *DB }

// NewAccounts は Accounts を作る。
func NewAccounts(db *DB) *Accounts { return &Accounts{db: db} }

const accountSelect = `
SELECT u.id, u.email, u.email_verified, u.password_hash, u.is_admin, u.is_locked, u.locked_at,
       p.employee_num, p.last_name, p.first_name, p.phs_number, p.organization_id
  FROM users u LEFT JOIN user_profiles p ON p.user_id = u.id `

func scanAccount(row pgx.Row) (*account.Account, *int64, error) {
	var (
		a                                account.Account
		id                               int64
		email, hash                      string
		lockedAt                         *time.Time
		employeeNum, lastName, firstName *string
		phs                              *string
		orgID                            *int64
	)
	err := row.Scan(&id, &email, &a.EmailVerified, &hash, &a.IsAdmin, &a.Locked, &lockedAt,
		&employeeNum, &lastName, &firstName, &phs, &orgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	a.ID, a.Email, a.PasswordHash, a.LockedAt = account.ID(id), account.EmailFromTrusted(email), account.PasswordHash(hash), lockedAt
	if employeeNum != nil {
		a.Profile = account.RestoreProfile(*employeeNum, *lastName, *firstName, phs)
	}
	return &a, orgID, nil
}

// FindByEmail は account.Repository の実装。
func (r *Accounts) FindByEmail(ctx context.Context, email string) (*account.Account, error) {
	a, _, err := scanAccount(r.db.q(ctx).QueryRow(ctx, accountSelect+"WHERE u.email = $1", email))
	return a, err
}

// FindByID は account.Repository の実装。
func (r *Accounts) FindByID(ctx context.Context, id account.ID) (*account.Account, error) {
	a, _, err := scanAccount(r.db.q(ctx).QueryRow(ctx, accountSelect+"WHERE u.id = $1", int64(id)))
	return a, err
}

// Create は account.Repository の実装。
func (r *Accounts) Create(ctx context.Context, a *account.Account) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		var id int64
		if err := r.db.q(ctx).QueryRow(ctx,
			`INSERT INTO users (email, email_verified, password_hash, is_admin, is_locked, locked_at)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			a.Email.String(), a.EmailVerified, string(a.PasswordHash), a.IsAdmin, a.Locked, a.LockedAt).Scan(&id); err != nil {
			return uniqueError(err)
		}
		if a.Profile != nil {
			if err := r.insertProfile(ctx, id, a.Profile); err != nil {
				return err
			}
		}
		a.ID = account.ID(id)
		return nil
	})
}

// Update は account.Repository の実装。
func (r *Accounts) Update(ctx context.Context, a *account.Account) error {
	_, err := r.db.q(ctx).Exec(ctx,
		`UPDATE users SET email_verified = $2, password_hash = $3, is_admin = $4, is_locked = $5, locked_at = $6,
		        updated_at = now()
		  WHERE id = $1`,
		int64(a.ID), a.EmailVerified, string(a.PasswordHash), a.IsAdmin, a.Locked, a.LockedAt)
	return err
}

// AddProfile は account.Repository の実装。
func (r *Accounts) AddProfile(ctx context.Context, id account.ID, p *account.Profile) error {
	return r.insertProfile(ctx, int64(id), p)
}

func (r *Accounts) insertProfile(ctx context.Context, id int64, p *account.Profile) error {
	var phs *string
	if p.PhsNumber != nil {
		v := p.PhsNumber.String()
		phs = &v
	}
	_, err := r.db.q(ctx).Exec(ctx,
		`INSERT INTO user_profiles (user_id, employee_num, last_name, first_name, phs_number) VALUES ($1, $2, $3, $4, $5)`,
		id, p.EmployeeNum.String(), p.LastName.String(), p.FirstName.String(), phs)
	return uniqueError(err)
}

// Find は session.Subjects の実装。アカウントと所属組織を返す。
func (r *Accounts) Find(ctx context.Context, id account.ID) (*session.Subject, error) {
	a, orgID, err := scanAccount(r.db.q(ctx).QueryRow(ctx, accountSelect+"WHERE u.id = $1", int64(id)))
	if err != nil || a == nil {
		return nil, err
	}
	s := &session.Subject{Account: a}
	if orgID == nil {
		return s, nil
	}
	o := &session.Organization{ID: *orgID}
	// 組織名は削除済みでも入れ、上位を含む名前は所属組織が削除済みなら空にする（Python 版と同じ）
	if err := r.db.q(ctx).QueryRow(ctx, `
WITH RECURSIVE chain AS (
    SELECT id, name, parent_id, 0 AS layer FROM organizations WHERE id = $1 AND deleted_at IS NULL
    UNION
    SELECT o.id, o.name, o.parent_id, c.layer - 1 FROM organizations o JOIN chain c ON o.id = c.parent_id
)
SELECT (SELECT name FROM organizations WHERE id = $1),
       COALESCE((SELECT string_agg(name, ' ' ORDER BY layer) FROM chain), '')`, *orgID).Scan(&o.Name, &o.FullName); err != nil {
		return nil, err
	}
	s.Organization = o
	return s, nil
}
