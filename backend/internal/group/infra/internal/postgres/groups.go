// Package postgres stores groups in groups, the people in them in group_members and their system
// users in group_system_users.
package postgres

import (
	"context"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/group/app"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/accountstatus"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

type PostgresGroupRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var _ domain.GroupRepository = (*PostgresGroupRepository)(nil)

func NewPostgresGroupRepository(db *database.DB, auditLog AuditLogWriter) *PostgresGroupRepository {
	return &PostgresGroupRepository{db: db, auditLog: auditLog}
}

const memberTypeAccount = "account"

// NextID makes a random ID. A collision, with a deleted group too, fails the insert (primary key).
func (r *PostgresGroupRepository) NextID(_ context.Context) (_ domain.GroupID, err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.NextID")
	random, err := secret.RandomString(domain.GroupIDRandomLength)
	if err != nil {
		return domain.GroupID{}, err
	}
	return domain.NewGroupID(domain.GroupIDPrefix + random)
}

const selectGroups = `
	SELECT id, name, description, version, created_at, updated_at,
	       COALESCE((SELECT array_agg(m.member_id) FROM group_members m
	                  WHERE m.group_id = groups.id AND m.member_type = 'account'), '{}'),
	       COALESCE((SELECT array_agg(m.member_id) FROM group_members m
	                  WHERE m.group_id = groups.id AND m.member_type = 'account' AND m.manager), '{}'),
	       COALESCE((SELECT array_agg(s.system_user_id) FROM group_system_users s WHERE s.group_id = groups.id), '{}')
	  FROM groups`

func (r *PostgresGroupRepository) List(ctx context.Context) (_ []*domain.Group, err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.List")
	return r.query(ctx, selectGroups+` WHERE deleted_at IS NULL ORDER BY created_at, id`)
}

func (r *PostgresGroupRepository) ListOf(ctx context.Context, account domain.AccountID) (_ []*domain.Group, err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.ListOf")
	return r.query(ctx, selectGroups+`
		WHERE deleted_at IS NULL
		  AND EXISTS (SELECT 1 FROM group_members m
		               WHERE m.group_id = groups.id AND m.member_type = 'account' AND m.member_id = $1)
		ORDER BY created_at, id`, memberID(account))
}

func (r *PostgresGroupRepository) Find(ctx context.Context, id domain.GroupID) (_ *domain.Group, err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.Find")
	return first(r.query(ctx, selectGroups+` WHERE id = $1 AND deleted_at IS NULL`, id.String()))
}

func (r *PostgresGroupRepository) FindOfSystemUser(ctx context.Context, systemUser domain.SystemUserID) (_ *domain.Group, err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.FindOfSystemUser")
	return first(r.query(ctx, selectGroups+`
		WHERE deleted_at IS NULL
		  AND EXISTS (SELECT 1 FROM group_system_users s WHERE s.group_id = groups.id AND s.system_user_id = $1)`, systemUser.String()))
}

func (r *PostgresGroupRepository) Create(ctx context.Context, group *domain.Group) (err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO groups (id, name, description, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			group.ID().String(), group.Name().String(), group.Description().String(),
			group.Version(), group.CreatedAt(), group.UpdatedAt())
		if constraint, _ := database.UniqueViolation(err); constraint == "groups_pkey" {
			return domain.ErrDuplicateGroupID
		}
		if err != nil {
			return err
		}
		return r.write(ctx, group)
	})
}

func (r *PostgresGroupRepository) Update(ctx context.Context, id domain.GroupID, change func(context.Context, *domain.Group) error) (err error) {
	defer derrors.Wrap(&err, "group.PostgresGroupRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := accountstatus.Hold(ctx, r.db); err != nil {
			return err
		}
		group, err := first(r.query(ctx, selectGroups+` WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id.String()))
		if err != nil {
			return err
		}
		if group == nil {
			return domain.ErrGroupNotFound
		}
		if err := change(ctx, group); err != nil {
			return err
		}
		if len(group.Events()) == 0 {
			return nil
		}
		if group.IsDeleted() {
			if _, err := r.db.Q(ctx).Exec(ctx, `UPDATE groups SET deleted_at = $2 WHERE id = $1`,
				group.ID().String(), group.DeletedAt()); err != nil {
				return err
			}
		} else if _, err := r.db.Q(ctx).Exec(ctx, `
			UPDATE groups SET name = $2, description = $3, version = $4, updated_at = $5 WHERE id = $1`,
			group.ID().String(), group.Name().String(), group.Description().String(),
			group.Version(), group.UpdatedAt()); err != nil {
			return err
		}
		return r.write(ctx, group)
	})
}

// write stores who and which system users are in the group (none once it is deleted), and the audit
// records of the events.
func (r *PostgresGroupRepository) write(ctx context.Context, group *domain.Group) error {
	querier := r.db.Q(ctx)
	for _, table := range []string{"group_members", "group_system_users"} {
		if _, err := querier.Exec(ctx, `DELETE FROM `+table+` WHERE group_id = $1`, group.ID().String()); err != nil {
			return err
		}
	}
	if !group.IsDeleted() {
		for _, member := range group.Members() {
			if _, err := querier.Exec(ctx, `
				INSERT INTO group_members (group_id, member_type, member_id, manager) VALUES ($1, $2, $3, $4)`,
				group.ID().String(), memberTypeAccount, memberID(member), group.IsManager(member)); err != nil {
				return err
			}
		}
		for _, systemUser := range group.SystemUsers() {
			_, err := querier.Exec(ctx, `INSERT INTO group_system_users (group_id, system_user_id) VALUES ($1, $2)`,
				group.ID().String(), systemUser.String())
			if constraint, _ := database.UniqueViolation(err); constraint == "group_system_users_system_user_id_key" {
				return domain.ErrSystemUserInAnotherGroup
			}
			if err != nil {
				return err
			}
		}
	}
	for _, event := range group.Events() {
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

func memberID(account domain.AccountID) string { return strconv.FormatInt(account.Int64(), 10) }

func (r *PostgresGroupRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.Group, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Group, error) {
		var (
			id, name, description string
			version               int64
			created, updated      time.Time
			memberIDs, managerIDs []string
			systemUserIDs         []string
		)
		if err := row.Scan(&id, &name, &description, &version, &created, &updated, &memberIDs, &managerIDs, &systemUserIDs); err != nil {
			return nil, err
		}
		members, err := accounts(memberIDs)
		if err != nil {
			return nil, err
		}
		managers, err := accounts(managerIDs)
		if err != nil {
			return nil, err
		}
		return domain.RestoreGroup(domain.GroupSnapshot{
			ID: domain.RestoreGroupID(id), Name: domain.RestoreGroupName(name),
			Description: domain.RestoreDescription(description), Members: members, Managers: managers,
			SystemUsers: systemUsers(systemUserIDs), Version: version,
			CreatedAt: created, UpdatedAt: updated,
		}), nil
	})
}

func accounts(ids []string) ([]domain.AccountID, error) {
	out := make([]domain.AccountID, len(ids))
	for i, id := range ids {
		v, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return nil, err
		}
		out[i] = domain.RestoreAccountID(v)
	}
	return out, nil
}

func systemUsers(ids []string) []domain.SystemUserID {
	out := make([]domain.SystemUserID, len(ids))
	for i, id := range ids {
		out[i] = domain.RestoreSystemUserID(id)
	}
	return out
}

func first(groups []*domain.Group, err error) (*domain.Group, error) {
	if err != nil || len(groups) == 0 {
		return nil, err
	}
	return groups[0], nil
}
