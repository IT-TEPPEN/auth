//go:build integration

package legacy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
)

var pg *pgtest.Server

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if pg, err = pgtest.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Stop(ctx)
	os.Exit(code)
}

const (
	su1 = "sysuser-AbCd1234"
	su2 = "sysuser-EfGh5678"
	ak1 = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	ak2 = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

// Times in optional_fields use datetime.isoformat(), as the Python version writes them.
const legacySeed = `
INSERT INTO authentications (id, email, password, validated, created_at, updated_at, delete_flag, is_locked, last_locked_at) VALUES
  (1, 'admin@example.com', encode(sha256(('AdminSalt0' || 'admin-password')::bytea), 'hex'), true,  '2024-01-01T00:00:00Z', '2024-01-02T00:00:00Z', false, false, NULL),
  (2, 'user@example.com',  encode(sha256(('Salt012345' || 'secret-pass')::bytea), 'hex'),    true,  '2024-02-01T00:00:00Z', '2024-02-02T00:00:00Z', false, false, NULL),
  (5, 'locked@example.com', encode(sha256(('LockSalt00' || 'x')::bytea), 'hex'),             false, '2024-03-01T00:00:00Z', '2024-03-02T00:00:00Z', false, true, '2024-03-03T00:00:00Z');
INSERT INTO salts (user_id, value) VALUES (1, 'AdminSalt0'), (2, 'Salt012345'), (5, 'LockSalt00');

INSERT INTO organizations (id, name, parent, created_at, updated_at, delete_flag) VALUES
  (3, '子組織', 1, now(), now(), false),
  (1, '本社', NULL, now(), now(), false),
  (7, '削除した組織', 1, now(), '2024-05-05T00:00:00Z', true);

INSERT INTO users (id, employee_num, last_name, first_name, phs_number, is_admin, belong_organization, created_at, updated_at) VALUES
  (1, 'A0001', '管理', '者', NULL, true, 1, now(), now()),
  (2, 'B0002', '山田', '太郎', '1234', false, 3, now(), now());

INSERT INTO validate_email_codes (user_id, code, failed_count, exp, created_at) VALUES
  (5, '123456', 2, now() + interval '10 minutes', now()),
  (2, '654321', NULL, NULL, now());

INSERT INTO reset_tokens (user_id, use_case, value, exp, created_at) VALUES
  (5, 'new_user', 'plain-reset-token', now() + interval '1 day', now()),
  (2, 'reset_password', 'no-expiry-token', NULL, now());

INSERT INTO sign_in_trials (id, email, trial_at, is_success, failure_reason, from_ip, user_agent) VALUES
  (10, 'locked@example.com', now(), false, 'invalid_password', '10.0.0.1', 'curl'),
  (11, 'user@example.com', now(), true, '', '10.0.0.2', 'Mozilla');

INSERT INTO valid_refresh_tokens (id, user_id, key, usecase, token_exp, exp, created_at, updated_at) VALUES
  (20, 2, 'session-key-1', 'authentication', now() + interval '7 days', NULL, now(), now()),
  (21, NULL, 'orphan', 'authentication', now(), NULL, now(), now());

INSERT INTO jwk (kid, n, e, kty, alg, created_at) VALUES
  ('access-old', 'n1', 'AQAB', 'RSA', 'RS256', '2024-01-01T00:00:00Z'),
  ('access-new', 'n2', 'AQAB', 'RSA', 'RS256', '2024-06-01T00:00:00Z');
INSERT INTO expired_jwk (kid, expired_at) VALUES ('access-old', '2024-02-01T00:00:00Z');
INSERT INTO jwk_secret (kid, n, e, kty, alg, created_at) VALUES ('refresh-1', 'n3', 'AQAB', 'RSA', 'RS256', now());

INSERT INTO sites (id, url, created_at, updated_at, delete_flag) VALUES
  (5, 'https://a.example.com/', now(), now(), false),
  (9, 'https://b.example.com/', now(), now(), false);

INSERT INTO system_users (id, created_at, is_deleted) VALUES
  ('` + su1 + `', '2024-04-01T00:00:00Z', false),
  ('` + su2 + `', '2024-04-02T00:00:00Z', true);
INSERT INTO system_user_versions (id, version, username, owner_id, is_active, optional_fields) VALUES
  ('` + su1 + `', 1, '旧い名前', 2, true, '{"updated_at": "2024-04-01T00:00:00+00:00", "application_urls": []}'),
  ('` + su1 + `', 2, '連携システム', 2, false, '{"updated_at": "2024-04-10T12:34:56.789012+00:00", "application_urls": ["https://z.example.com", "https://a.example.com"]}'),
  ('` + su2 + `', 1, '削除したシステム', 1, true, '{"updated_at": "2024-04-02T00:00:00+00:00", "application_urls": [], "deleted_at": "2024-04-20T00:00:00+00:00"}');
INSERT INTO system_user_current_versions (id, version, newest_version) VALUES
  ('` + su1 + `', 2, 2), ('` + su2 + `', 1, 1);

INSERT INTO system_user_access_keys (id, name, system_user_id, hashed_access_key, is_active, created_by, optional_fields) VALUES
  ('` + ak1 + `', '本番用', '` + su1 + `', 'hash-1', true, 2, '{"updated_at": "2024-04-11T00:00:00+00:00", "description": "説明"}'),
  ('` + ak2 + `', '無期限', '` + su1 + `', 'hash-2', false, 1, '{"updated_at": "2024-04-12T00:00:00.5+00:00", "description": null}');
INSERT INTO expired_system_user_access_keys (id, expired_at) VALUES ('` + ak1 + `', '2025-04-11T00:00:00Z');

INSERT INTO temporary_tokens (token, user_id, token_for, created_at, expired_at) VALUES
  ('plain-temporary-token', '` + su1 + `', 'https://z.example.com', now(), now() + interval '5 minutes');
`

// newLegacy creates the Python version's schema (alembic upgrade head) and loads legacySeed.
func newLegacy(t *testing.T) *pgxpool.Pool {
	t.Helper()
	db := pg.NewDatabase(t)
	pg.Alembic(t, db, "upgrade", "head")
	pool := pg.Connect(t, db)
	if _, err := pool.Exec(context.Background(), legacySeed); err != nil {
		t.Fatal(err)
	}
	return pool
}

func newTarget(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestImport(t *testing.T) {
	ctx := context.Background()
	src, dst := newLegacy(t), newTarget(t)

	report, err := Import(ctx, src, dst, Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + report.String())

	t.Run("件数", func(t *testing.T) {
		want := map[string][3]int{ // source, imported, skipped
			"users": {3, 3, 0}, "organizations": {3, 3, 0}, "user_profiles": {2, 2, 0},
			"email_verification_codes": {2, 1, 1}, "password_tokens": {2, 1, 1},
			"sign_in_attempts": {2, 2, 0}, "refresh_sessions": {2, 1, 1}, "signing_keys": {3, 3, 0},
			"sites": {2, 2, 0}, "system_users": {2, 2, 0}, "system_user_access_keys": {2, 2, 0},
			"temporary_tokens": {1, 1, 0},
		}
		if len(report.Tables) != len(want) {
			t.Errorf("テーブルの数: %d", len(report.Tables))
		}
		for _, tr := range report.Tables {
			skipped := 0
			for _, n := range tr.Skipped {
				skipped += n
			}
			if got := [3]int{tr.Source, tr.Imported, skipped}; got != want[tr.Table] {
				t.Errorf("%s: got %v, want %v", tr.Table, got, want[tr.Table])
			}
		}
	})

	t.Run("パスワードは Python 版と同じもので照合できる", func(t *testing.T) {
		var hash string
		mustScan(t, dst.QueryRow(ctx, "SELECT password_hash FROM users WHERE id = 2"), &hash)
		if ok, rehash, err := accountinfra.Verify(hash, "secret-pass"); !ok || !rehash || err != nil {
			t.Errorf("ok=%v rehash=%v err=%v hash=%s", ok, rehash, err, hash)
		}
		if ok, _, _ := accountinfra.Verify(hash, "wrong"); ok {
			t.Error("誤ったパスワードで照合できました")
		}
	})

	t.Run("ユーザー", func(t *testing.T) {
		var admin, verified, locked bool
		var lockedAt *time.Time
		mustScan(t, dst.QueryRow(ctx, "SELECT is_admin, email_verified FROM users WHERE id = 1"), &admin, &verified)
		if !admin || !verified {
			t.Errorf("管理者: is_admin=%v email_verified=%v", admin, verified)
		}
		mustScan(t, dst.QueryRow(ctx, "SELECT is_admin, email_verified, is_locked, locked_at FROM users WHERE id = 5"), &admin, &verified, &locked, &lockedAt)
		if admin || verified || !locked || lockedAt == nil {
			t.Errorf("ロック中のユーザー: is_admin=%v email_verified=%v is_locked=%v locked_at=%v", admin, verified, locked, lockedAt)
		}
		var org int64
		var phs string
		mustScan(t, dst.QueryRow(ctx, "SELECT organization_id, phs_number FROM user_profiles WHERE user_id = 2"), &org, &phs)
		if org != 3 || phs != "1234" {
			t.Errorf("ユーザー情報: organization_id=%d phs_number=%s", org, phs)
		}
	})

	t.Run("組織", func(t *testing.T) {
		var deletedAt *time.Time
		var parent *int64
		mustScan(t, dst.QueryRow(ctx, "SELECT parent_id, deleted_at FROM organizations WHERE id = 7"), &parent, &deletedAt)
		if parent == nil || *parent != 1 || deletedAt == nil || !deletedAt.Equal(time.Date(2024, 5, 5, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("削除した組織: parent=%v deleted_at=%v", parent, deletedAt)
		}
		mustScan(t, dst.QueryRow(ctx, "SELECT deleted_at FROM organizations WHERE id = 3"), &deletedAt)
		if deletedAt != nil {
			t.Errorf("削除していない組織: deleted_at=%v", deletedAt)
		}
	})

	t.Run("トークンは値ではなくハッシュで保存する", func(t *testing.T) {
		var n int
		mustScan(t, dst.QueryRow(ctx, "SELECT count(*) FROM password_tokens WHERE token_hash = $1 AND user_id = 5 AND purpose = 'new_user'", HashToken("plain-reset-token")), &n)
		if n != 1 {
			t.Error("パスワード設定用のトークンが見つかりません")
		}
		mustScan(t, dst.QueryRow(ctx, "SELECT count(*) FROM temporary_tokens WHERE token_hash = $1 AND system_user_id = $2 AND audience = 'https://z.example.com'", HashToken("plain-temporary-token"), su1), &n)
		if n != 1 {
			t.Error("一時トークンが見つかりません")
		}
		mustScan(t, dst.QueryRow(ctx, "SELECT count(*) FROM password_tokens WHERE token_hash LIKE 'plain%' OR token_hash LIKE 'no-%'"), &n)
		if n != 0 {
			t.Error("トークンの値がそのまま保存されています")
		}
	})

	t.Run("リフレッシュセッション", func(t *testing.T) {
		var id int64
		var key, aud string
		mustScan(t, dst.QueryRow(ctx, "SELECT id, session_key, audience FROM refresh_sessions WHERE user_id = 2"), &id, &key, &aud)
		if id != 20 || key != "session-key-1" || aud != "authentication" {
			t.Errorf("id=%d key=%s audience=%s", id, key, aud)
		}
	})

	t.Run("署名鍵", func(t *testing.T) {
		rows, err := dst.Query(ctx, "SELECT kid, purpose, expires_at IS NOT NULL FROM signing_keys ORDER BY kid")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var kid, purpose string
			var expiring bool
			if err := rows.Scan(&kid, &purpose, &expiring); err != nil {
				t.Fatal(err)
			}
			got = append(got, fmt.Sprintf("%s:%s:%v", kid, purpose, expiring))
		}
		want := "access-new:access_token:false access-old:access_token:true refresh-1:refresh_token:false"
		if strings.Join(got, " ") != want {
			t.Errorf("got %v", got)
		}
	})

	t.Run("システムユーザーは現在の版を移す", func(t *testing.T) {
		var name string
		var owner int64
		var active bool
		var urls []string
		var updatedAt time.Time
		var deletedAt *time.Time
		mustScan(t, dst.QueryRow(ctx, "SELECT name, owner_id, is_active, application_urls, updated_at, deleted_at FROM system_users WHERE id = $1", su1),
			&name, &owner, &active, &urls, &updatedAt, &deletedAt)
		if name != "連携システム" || owner != 2 || active || strings.Join(urls, ",") != "https://z.example.com,https://a.example.com" || deletedAt != nil {
			t.Errorf("name=%s owner=%d active=%v urls=%v deleted_at=%v", name, owner, active, urls, deletedAt)
		}
		if !updatedAt.Equal(time.Date(2024, 4, 10, 12, 34, 56, 789012000, time.UTC)) {
			t.Errorf("updated_at=%v", updatedAt)
		}
		mustScan(t, dst.QueryRow(ctx, "SELECT deleted_at FROM system_users WHERE id = $1", su2), &deletedAt)
		if deletedAt == nil || !deletedAt.Equal(time.Date(2024, 4, 20, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("削除したシステムユーザー: deleted_at=%v", deletedAt)
		}
	})

	t.Run("アクセスキー", func(t *testing.T) {
		var desc *string
		var createdAt time.Time
		var expiresAt *time.Time
		var createdBy int64
		mustScan(t, dst.QueryRow(ctx, "SELECT description, created_at, expires_at, created_by FROM system_user_access_keys WHERE id = $1", ak1), &desc, &createdAt, &expiresAt, &createdBy)
		if desc == nil || *desc != "説明" || createdBy != 2 || expiresAt == nil ||
			!createdAt.Equal(time.Date(2024, 4, 11, 0, 0, 0, 0, time.UTC)) || !expiresAt.Equal(time.Date(2025, 4, 11, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("description=%v created_at=%v expires_at=%v created_by=%d", desc, createdAt, expiresAt, createdBy)
		}
		mustScan(t, dst.QueryRow(ctx, "SELECT description, expires_at FROM system_user_access_keys WHERE id = $1", ak2), &desc, &expiresAt)
		if desc != nil || expiresAt != nil {
			t.Errorf("無期限のキー: description=%v expires_at=%v", desc, expiresAt)
		}
	})

	t.Run("新しい行は移した ID の続きから採番する", func(t *testing.T) {
		checks := map[string]string{
			"users":         "INSERT INTO users (email, password_hash) VALUES ('new@example.com', 'x') RETURNING id",
			"organizations": "INSERT INTO organizations (name) VALUES ('新組織') RETURNING id",
			"sites":         "INSERT INTO sites (url) VALUES ('https://c.example.com/') RETURNING id",
			"sign_in_attempts": "INSERT INTO sign_in_attempts (email, attempted_at, succeeded, failure_reason, ip_address, user_agent) " +
				"VALUES ('a', now(), true, '', '', '') RETURNING id",
			"refresh_sessions": "INSERT INTO refresh_sessions (user_id, session_key, audience, expires_at) VALUES (1, 'k', 'a', now()) RETURNING id",
		}
		want := map[string]int64{"users": 6, "organizations": 8, "sites": 10, "sign_in_attempts": 12, "refresh_sessions": 21}
		for table, q := range checks {
			var id int64
			mustScan(t, dst.QueryRow(ctx, q), &id)
			if id != want[table] {
				t.Errorf("%s: id=%d, want %d", table, id, want[table])
			}
		}
	})
}

func TestImportDryRunWritesNothing(t *testing.T) {
	ctx := context.Background()
	src, dst := newLegacy(t), newTarget(t)

	report, err := Import(ctx, src, dst, Options{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if !report.DryRun || len(report.Tables) == 0 {
		t.Errorf("report = %+v", report)
	}
	assertEmpty(t, dst)

	// A real import still works after a dry run.
	if _, err := Import(ctx, src, dst, Options{}); err != nil {
		t.Fatal(err)
	}
}

func TestImportRefusesNonEmptyTarget(t *testing.T) {
	ctx := context.Background()
	src, dst := newLegacy(t), newTarget(t)
	if _, err := Import(ctx, src, dst, Options{}); err != nil {
		t.Fatal(err)
	}

	_, err := Import(ctx, src, dst, Options{})
	if !errors.Is(err, ErrTargetNotEmpty) {
		t.Errorf("err = %v", err)
	}
}

// Several servers that start together with LEGACY_DATABASE_URL: one imports, the others find the
// target not empty.
func TestConcurrentImportsImportOnce(t *testing.T) {
	ctx := context.Background()
	src, dst := newLegacy(t), newTarget(t)
	const n = 3
	errs := make(chan error, n)
	for range n {
		go func() {
			_, err := Import(ctx, src, dst, Options{})
			errs <- err
		}()
	}
	var ok, notEmpty int
	for range n {
		switch err := <-errs; {
		case err == nil:
			ok++
		case errors.Is(err, ErrTargetNotEmpty):
			notEmpty++
		default:
			t.Errorf("err = %v", err)
		}
	}
	if ok != 1 || notEmpty != n-1 {
		t.Errorf("imported %d times, not empty %d times", ok, notEmpty)
	}
	var users int
	mustScan(t, dst.QueryRow(ctx, "SELECT count(*) FROM users"), &users)
	if users != 3 {
		t.Errorf("users = %d", users)
	}
}

func TestImportFailureWritesNothing(t *testing.T) {
	ctx := context.Background()
	src, dst := newLegacy(t), newTarget(t)
	// A system user without a current version makes a later table fail.
	if _, err := src.Exec(ctx, "DELETE FROM system_user_current_versions WHERE id = $1", su2); err != nil {
		t.Fatal(err)
	}

	_, err := Import(ctx, src, dst, Options{})
	if err == nil || !strings.Contains(err.Error(), su2) {
		t.Fatalf("err = %v", err)
	}
	assertEmpty(t, dst)
}

func TestImportEmptyLegacyDatabase(t *testing.T) {
	ctx := context.Background()
	db := pg.NewDatabase(t)
	pg.Alembic(t, db, "upgrade", "head")

	report, err := Import(ctx, pg.Connect(t, db), newTarget(t), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range report.Tables {
		if tr.Source != 0 || tr.Imported != 0 {
			t.Errorf("%+v", tr)
		}
	}
}

func assertEmpty(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, table := range targetTables {
		var n int
		mustScan(t, pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table), &n)
		if n != 0 {
			t.Errorf("%s に %d 行あります", table, n)
		}
	}
}

type scanner interface{ Scan(...any) error }

func mustScan(t *testing.T, row scanner, dest ...any) {
	t.Helper()
	if err := row.Scan(dest...); err != nil {
		t.Fatal(err)
	}
}

// Production runs Python version 0.0.12, whose last migration is 60cf9bceba08: no system user tables.
func TestImportFromVersionWithoutSystemUsers(t *testing.T) {
	ctx := context.Background()
	db := pg.NewDatabase(t)
	pg.Alembic(t, db, "upgrade", "60cf9bceba08")
	src := pg.Connect(t, db)
	seed := legacySeed[:strings.Index(legacySeed, "INSERT INTO system_users")]
	if _, err := src.Exec(ctx, seed); err != nil {
		t.Fatal(err)
	}
	dst := newTarget(t)

	report, err := Import(ctx, src, dst, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]TableReport{}
	for _, tr := range report.Tables {
		got[tr.Table] = tr
	}
	for _, table := range []string{"system_users", "system_user_access_keys", "temporary_tokens"} {
		if tr := got[table]; !tr.NoSource || tr.Source != 0 || tr.Imported != 0 {
			t.Errorf("%s: %+v", table, tr)
		}
	}
	if tr := got["users"]; tr.NoSource || tr.Imported != 3 {
		t.Errorf("users: %+v", tr)
	}
	if !strings.Contains(report.String(), "移行元にテーブルがない") {
		t.Errorf("report:\n%s", report)
	}
}

// The Python version compared addresses exactly; the Go version ignores case (migration 0004).
func TestImportRefusesEmailsThatDifferOnlyInCase(t *testing.T) {
	ctx := context.Background()
	src, dst := newLegacy(t), newTarget(t)
	if _, err := src.Exec(ctx, `INSERT INTO authentications (id, email, password, validated, created_at, updated_at, delete_flag, is_locked)
		VALUES (9, 'User@Example.com', 'x', true, now(), now(), false, false)`); err != nil {
		t.Fatal(err)
	}

	_, err := Import(ctx, src, dst, Options{})
	if err == nil || !strings.Contains(err.Error(), "user@example.com") {
		t.Fatalf("err = %v", err)
	}
	assertEmpty(t, dst)
}
