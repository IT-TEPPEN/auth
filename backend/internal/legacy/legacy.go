// Package legacy copies data from the Python version's database (IT-TEPPEN/authentication auth-api).
//
// See docs/database/README.md for the table mapping. IDs are kept, so IDs stored by other systems stay valid.
package legacy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

type Options struct {
	// DryRun runs everything and then rolls back the target.
	DryRun bool
}

type TableReport struct {
	Table    string
	Source   int            // rows read from the source
	Imported int            // rows written to the target
	Skipped  map[string]int // rows not copied, by reason
	// NoSource: the source has no such tables (system users came with Python version 0.0.13).
	NoSource bool
}

type Report struct {
	Tables []TableReport
	DryRun bool
}

func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-26s %8s %8s  %s\n", "移行先のテーブル", "移行元", "移行", "移さなかった行")
	for _, t := range r.Tables {
		var skipped []string
		for reason, n := range t.Skipped {
			skipped = append(skipped, fmt.Sprintf("%s: %d", reason, n))
		}
		if t.NoSource {
			skipped = append(skipped, "移行元にテーブルがない（0.0.12 以前の版）")
		}
		fmt.Fprintf(&b, "%-26s %8d %8d  %s\n", t.Table, t.Source, t.Imported, strings.Join(skipped, ", "))
	}
	if r.DryRun {
		b.WriteString("（ドライランのため、移行先には書き込んでいません）\n")
	}
	return b.String()
}

// ErrTargetNotEmpty: the target already has data (imported before, or used by the Go version).
var ErrTargetNotEmpty = errors.New("移行先が空ではありません")

// importLockKey makes servers that import at startup wait for each other; the later ones then
// find the target not empty.
const importLockKey = 0x617574685f6c6567 // "auth_leg"

// targetTables must be empty before importing.
var targetTables = []string{
	"users", "organizations", "user_profiles", "email_verification_codes", "password_tokens",
	"sign_in_attempts", "refresh_sessions", "signing_keys", "sites",
	"system_users", "system_user_access_keys", "temporary_tokens",
}

// identityTables continue numbering after the imported IDs.
var identityTables = []string{"users", "organizations", "sign_in_attempts", "refresh_sessions", "sites"}

// Import reads src as a single snapshot and writes dst in one transaction, so a failure writes nothing.
// It refuses a non-empty dst.
func Import(ctx context.Context, src, dst *pgxpool.Pool, opts Options) (Report, error) {
	report := Report{DryRun: opts.DryRun}

	srcTx, err := src.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return report, fmt.Errorf("移行元に接続できません: %w", err)
	}
	defer srcTx.Rollback(ctx)

	dstTx, err := dst.Begin(ctx)
	if err != nil {
		return report, fmt.Errorf("移行先に接続できません: %w", err)
	}
	defer dstTx.Rollback(ctx)

	if _, err := dstTx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(importLockKey)); err != nil {
		return report, err
	}
	if err := ensureEmpty(ctx, dstTx); err != nil {
		return report, err
	}
	if err := ensureEmailsUnique(ctx, srcTx); err != nil {
		return report, err
	}

	steps := []step{
		importUsers,
		importOrganizations,
		importUserProfiles,
		importEmailVerificationCodes,
		importPasswordTokens,
		importSignInAttempts,
		importRefreshSessions,
		importSigningKeys,
		importSites,
		ifSourceHas("system_users", importSystemUsers, "system_users", "system_user_versions", "system_user_current_versions"),
		ifSourceHas("system_user_access_keys", importAccessKeys, "system_user_access_keys", "expired_system_user_access_keys"),
		ifSourceHas("temporary_tokens", importTemporaryTokens, "temporary_tokens"),
	}
	for _, step := range steps {
		t, err := step(ctx, srcTx, dstTx)
		if err != nil {
			return report, fmt.Errorf("%s の移行に失敗しました: %w", t.Table, err)
		}
		if err := verifyCount(ctx, dstTx, t); err != nil {
			return report, err
		}
		report.Tables = append(report.Tables, t)
	}

	for _, table := range identityTables {
		q := fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%[1]s', 'id'), COALESCE(MAX(id), 1), MAX(id) IS NOT NULL) FROM %[1]s`, table)
		if _, err := dstTx.Exec(ctx, q); err != nil {
			return report, fmt.Errorf("%s の採番の設定に失敗しました: %w", table, err)
		}
	}

	if opts.DryRun {
		return report, nil
	}
	if err := dstTx.Commit(ctx); err != nil {
		return report, err
	}
	return report, nil
}

type step = func(context.Context, pgx.Tx, pgx.Tx) (TableReport, error)

// ifSourceHas runs the step only if the source has all the tables. Python versions before 0.0.13
// (0.0.12 is in production) have no system user tables; there is nothing to copy then.
func ifSourceHas(table string, run step, sources ...string) step {
	return func(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
		for _, name := range sources {
			var exists bool
			if err := src.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists); err != nil {
				return TableReport{Table: table}, err
			}
			if !exists {
				return TableReport{Table: table, Skipped: map[string]int{}, NoSource: true}, nil
			}
		}
		return run(ctx, src, dst)
	}
}

func ensureEmpty(ctx context.Context, tx pgx.Tx) error {
	for _, table := range targetTables {
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+table+")").Scan(&exists); err != nil {
			return fmt.Errorf("移行先のテーブル %s を確認できません（マイグレーションは済んでいますか）: %w", table, err)
		}
		if exists {
			return fmt.Errorf("%w（%s に行があります）。空のデータベースに移行してください", ErrTargetNotEmpty, table)
		}
	}
	return nil
}

// ensureEmailsUnique: addresses are unique without regard to case in the Go version (migration 0004),
// but the Python version compared them exactly. Name the pairs instead of failing on the unique index.
func ensureEmailsUnique(ctx context.Context, src pgx.Tx) error {
	var duplicates *string
	err := src.QueryRow(ctx, `SELECT string_agg(address, ', ') FROM (
		SELECT lower(email) AS address FROM authentications GROUP BY lower(email) HAVING count(*) > 1) d`).Scan(&duplicates)
	if err != nil {
		return err
	}
	if duplicates != nil {
		return fmt.Errorf("移行元に、大文字と小文字だけが違うメールアドレスのアカウントがあります: %s。"+
			"Go 版では同じアドレスとして扱うため移せません。どちらかのアドレスを変えてから移行してください", *duplicates)
	}
	return nil
}

func verifyCount(ctx context.Context, tx pgx.Tx, t TableReport) error {
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+t.Table).Scan(&n); err != nil {
		return err
	}
	if n != t.Imported {
		return fmt.Errorf("%s の件数が一致しません（書いた行: %d、移行先の行: %d）", t.Table, t.Imported, n)
	}
	skipped := 0
	for _, s := range t.Skipped {
		skipped += s
	}
	if t.Source != t.Imported+skipped {
		return fmt.Errorf("%s の件数が一致しません（移行元: %d、移行: %d、移さなかった行: %d）", t.Table, t.Source, t.Imported, skipped)
	}
	return nil
}

// copyRows skips a row with skipReason when convert returns nil.
func copyRows(
	ctx context.Context, src, dst pgx.Tx,
	table string, columns []string, query string,
	convert func(pgx.Rows) (row []any, skipReason string, err error),
) (TableReport, error) {
	t := TableReport{Table: table, Skipped: map[string]int{}}
	rows, err := src.Query(ctx, query)
	if err != nil {
		return t, err
	}
	var out [][]any
	for rows.Next() {
		t.Source++
		row, reason, err := convert(rows)
		if err != nil {
			rows.Close()
			return t, fmt.Errorf("%d 行目: %w", t.Source, err)
		}
		if row == nil {
			t.Skipped[reason]++
			continue
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return t, err
	}
	n, err := dst.CopyFrom(ctx, pgx.Identifier{table}, columns, pgx.CopyFromRows(out))
	if err != nil {
		return t, err
	}
	t.Imported = int(n)
	return t, nil
}

func importUsers(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "users",
		[]string{"id", "email", "email_verified", "password_hash", "is_admin", "is_locked", "locked_at", "created_at", "updated_at"},
		`SELECT a.id, a.email, a.validated, a.password, s.value, COALESCE(u.is_admin, false),
		        a.is_locked, a.last_locked_at, a.created_at, a.updated_at
		   FROM authentications a
		   LEFT JOIN salts s ON s.user_id = a.id
		   LEFT JOIN users u ON u.id = a.id
		  ORDER BY a.id`,
		func(r pgx.Rows) ([]any, string, error) {
			var (
				id                       int64
				email, hash              string
				salt                     *string
				validated, admin, locked bool
				lockedAt                 *time.Time
				createdAt, updatedAt     time.Time
			)
			if err := r.Scan(&id, &email, &validated, &hash, &salt, &admin, &locked, &lockedAt, &createdAt, &updatedAt); err != nil {
				return nil, "", err
			}
			if salt == nil {
				return nil, "", fmt.Errorf("ユーザー %d の salt がありません", id)
			}
			return []any{id, email, validated, accountinfra.Legacy(*salt, hash), admin, locked, lockedAt, createdAt, updatedAt}, "", nil
		})
}

func importOrganizations(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "organizations",
		[]string{"id", "name", "parent_id", "created_at", "updated_at", "deleted_at"},
		`SELECT id, name, parent, created_at, updated_at, delete_flag FROM organizations ORDER BY id`,
		func(r pgx.Rows) ([]any, string, error) {
			var (
				id                   int64
				name                 string
				parent               *int64
				createdAt, updatedAt time.Time
				deleted              bool
			)
			if err := r.Scan(&id, &name, &parent, &createdAt, &updatedAt, &deleted); err != nil {
				return nil, "", err
			}
			var deletedAt *time.Time
			if deleted {
				// The Python version has no deletion time, so the last update time is used.
				deletedAt = &updatedAt
			}
			return []any{id, name, parent, createdAt, updatedAt, deletedAt}, "", nil
		})
}

func importUserProfiles(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "user_profiles",
		[]string{"user_id", "employee_num", "last_name", "first_name", "phs_number", "organization_id", "created_at", "updated_at"},
		`SELECT id, employee_num, last_name, first_name, phs_number, belong_organization, created_at, updated_at
		   FROM users ORDER BY id`,
		passThrough(8))
}

func importEmailVerificationCodes(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "email_verification_codes",
		[]string{"user_id", "code", "failed_count", "expires_at", "created_at"},
		`SELECT user_id, code, COALESCE(failed_count, 0), exp, created_at FROM validate_email_codes ORDER BY user_id`,
		func(r pgx.Rows) ([]any, string, error) {
			v, err := r.Values()
			if err != nil {
				return nil, "", err
			}
			if v[3] == nil {
				return nil, "有効期限がない", nil
			}
			return v, "", nil
		})
}

func importPasswordTokens(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "password_tokens",
		[]string{"token_hash", "user_id", "purpose", "expires_at", "created_at"},
		`SELECT value, user_id, use_case, exp, created_at FROM reset_tokens ORDER BY id`,
		func(r pgx.Rows) ([]any, string, error) {
			var (
				value, purpose string
				userID         int64
				exp            *time.Time
				createdAt      time.Time
			)
			if err := r.Scan(&value, &userID, &purpose, &exp, &createdAt); err != nil {
				return nil, "", err
			}
			if exp == nil {
				return nil, "有効期限がない", nil
			}
			return []any{HashToken(value), userID, purpose, *exp, createdAt}, "", nil
		})
}

func importSignInAttempts(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "sign_in_attempts",
		[]string{"id", "email", "attempted_at", "succeeded", "failure_reason", "ip_address", "user_agent"},
		`SELECT id, email, trial_at, is_success, failure_reason, from_ip, user_agent FROM sign_in_trials ORDER BY id`,
		passThrough(7))
}

func importRefreshSessions(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "refresh_sessions",
		[]string{"id", "user_id", "session_key", "audience", "expires_at", "created_at", "updated_at"},
		`SELECT id, user_id, key, usecase, token_exp, created_at, updated_at FROM valid_refresh_tokens ORDER BY id`,
		func(r pgx.Rows) ([]any, string, error) {
			v, err := r.Values()
			if err != nil {
				return nil, "", err
			}
			if v[1] == nil {
				return nil, "ユーザーがない", nil
			}
			if v[4] == nil {
				return nil, "有効期限がない", nil
			}
			return v, "", nil
		})
}

func importSigningKeys(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "signing_keys",
		[]string{"kid", "purpose", "kty", "alg", "n", "e", "created_at", "expires_at"},
		`SELECT k.kid, 'access_token', k.kty, k.alg, k.n, k.e, k.created_at, x.expired_at
		   FROM jwk k LEFT JOIN expired_jwk x ON x.kid = k.kid
		 UNION ALL
		 SELECT k.kid, 'refresh_token', k.kty, k.alg, k.n, k.e, k.created_at, x.expired_at
		   FROM jwk_secret k LEFT JOIN expired_jwk_secret x ON x.kid = k.kid
		 ORDER BY 7, 1`,
		passThrough(8))
}

func importSites(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "sites",
		[]string{"id", "url", "created_at", "updated_at"},
		`SELECT id, url, created_at, updated_at FROM sites ORDER BY id`,
		passThrough(4))
}

// The Python version keeps one row per system user version; only the current version is copied.
func importSystemUsers(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "system_users",
		[]string{"id", "name", "owner_id", "is_active", "application_urls", "created_at", "updated_at", "deleted_at"},
		`SELECT s.id, v.username, v.owner_id, v.is_active,
		        ARRAY(SELECT jsonb_array_elements_text(COALESCE(v.optional_fields -> 'application_urls', '[]'::jsonb))),
		        s.created_at, v.optional_fields ->> 'updated_at', v.optional_fields ->> 'deleted_at', s.is_deleted
		   FROM system_users s
		   LEFT JOIN system_user_current_versions c ON c.id = s.id
		   LEFT JOIN system_user_versions v ON v.id = s.id AND v.version = c.version
		  ORDER BY s.created_at, s.id`,
		func(r pgx.Rows) ([]any, string, error) {
			var (
				id                 string
				name               *string
				ownerID            *int64
				active             *bool
				urls               []string
				createdAt          time.Time
				updatedRaw, delRaw *string
				deleted            bool
			)
			if err := r.Scan(&id, &name, &ownerID, &active, &urls, &createdAt, &updatedRaw, &delRaw, &deleted); err != nil {
				return nil, "", err
			}
			if name == nil {
				return nil, "", fmt.Errorf("システムユーザー %s の現在の版がありません", id)
			}
			updatedAt, err := parseTimeOr(updatedRaw, createdAt)
			if err != nil {
				return nil, "", fmt.Errorf("システムユーザー %s の updated_at: %w", id, err)
			}
			var deletedAt *time.Time
			if delRaw != nil {
				t, err := parseTime(*delRaw)
				if err != nil {
					return nil, "", fmt.Errorf("システムユーザー %s の deleted_at: %w", id, err)
				}
				deletedAt = &t
			} else if deleted {
				deletedAt = &updatedAt
			}
			if urls == nil {
				urls = []string{}
			}
			return []any{id, *name, *ownerID, *active, urls, createdAt, updatedAt, deletedAt}, "", nil
		})
}

func importAccessKeys(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "system_user_access_keys",
		[]string{"id", "system_user_id", "name", "description", "key_hash", "is_active", "created_by", "created_at", "expires_at"},
		`SELECT k.id, k.system_user_id, k.name, k.optional_fields ->> 'description', k.hashed_access_key,
		        k.is_active, k.created_by, k.optional_fields ->> 'updated_at', x.expired_at
		   FROM system_user_access_keys k
		   LEFT JOIN expired_system_user_access_keys x ON x.id = k.id
		  ORDER BY k.id`,
		func(r pgx.Rows) ([]any, string, error) {
			var (
				id, systemUserID, name, keyHash string
				description, createdRaw         *string
				active                          bool
				createdBy                       int64
				expiresAt                       *time.Time
			)
			if err := r.Scan(&id, &systemUserID, &name, &description, &keyHash, &active, &createdBy, &createdRaw, &expiresAt); err != nil {
				return nil, "", err
			}
			kid, err := parseUUID(id)
			if err != nil {
				return nil, "", err
			}
			if createdRaw == nil {
				return nil, "", fmt.Errorf("アクセスキー %s の作成日時がありません", id)
			}
			// The Python version stores the creation time in optional_fields.updated_at.
			createdAt, err := parseTime(*createdRaw)
			if err != nil {
				return nil, "", fmt.Errorf("アクセスキー %s の作成日時: %w", id, err)
			}
			return []any{kid, systemUserID, name, description, keyHash, active, createdBy, createdAt, expiresAt}, "", nil
		})
}

func importTemporaryTokens(ctx context.Context, src, dst pgx.Tx) (TableReport, error) {
	return copyRows(ctx, src, dst, "temporary_tokens",
		[]string{"token_hash", "system_user_id", "audience", "created_at", "expires_at"},
		`SELECT token, user_id, token_for, created_at, expired_at FROM temporary_tokens ORDER BY created_at, token`,
		func(r pgx.Rows) ([]any, string, error) {
			var (
				token, userID, audience string
				createdAt, expiresAt    time.Time
			)
			if err := r.Scan(&token, &userID, &audience, &createdAt, &expiresAt); err != nil {
				return nil, "", err
			}
			return []any{HashToken(token), userID, audience, createdAt, expiresAt}, "", nil
		})
}

// HashToken matches secret.Hash.
func HashToken(token string) string { return secret.Hash(token) }

func passThrough(n int) func(pgx.Rows) ([]any, string, error) {
	return func(r pgx.Rows) ([]any, string, error) {
		v, err := r.Values()
		if err != nil {
			return nil, "", err
		}
		if len(v) != n {
			return nil, "", fmt.Errorf("列の数が %d ではありません: %d", n, len(v))
		}
		return v, "", nil
	}
}

func parseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return u, fmt.Errorf("UUID ではありません: %q", s)
	}
	return u, nil
}

// parseTime reads Python's datetime.isoformat(). A time without a zone is UTC.
func parseTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("日時として読めません: " + s)
}

func parseTimeOr(s *string, fallback time.Time) (time.Time, error) {
	if s == nil {
		return fallback, nil
	}
	return parseTime(*s)
}
