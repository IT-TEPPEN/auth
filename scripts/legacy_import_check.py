"""Create data through the Python version's API and check that import-legacy copies it.

The integration test uses hand-written rows; this script checks the formats the Python version
actually stores (ID formats, datetime strings, ...).

    API_TESTER_DIR=../authentication/api-tester python scripts/legacy_import_check.py

Needs api-tester's requirements, psycopg2-binary, Go and Docker.
"""

import hashlib
import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
API_TESTER_DIR = Path(os.getenv("API_TESTER_DIR", ROOT.parent / "authentication" / "api-tester")).resolve()
sys.path.insert(0, str(API_TESTER_DIR))

import psycopg2  # noqa: E402
import requests  # noqa: E402
from support.api import AuthApi  # noqa: E402
from support.stack import AuthStack  # noqa: E402


def seed(base: str, api: AuthApi, settings):
    """Call the API so that every migrated table gets rows."""
    admin = api.sign_in(settings.admin_email, settings.admin_password)
    u1 = api.new_user(admin)
    u2 = api.new_user(admin, phs_number="1234")
    api.create_user(admin)  # no password yet, so a password token remains
    session, _ = api.sign_up()  # no profile
    assert session.post(f"{base}/auth/validate-code").status_code == 201
    requests.post(f"{base}/auth/sign-in", json={"email": u2.email, "password": "wrong"})  # failed attempt

    root = api.create_organization(admin, name="本社")
    child = api.create_organization(admin, name="子組織", parent=root["id"])
    gone = api.create_organization(admin, name="削除する組織", parent=root["id"])
    assert admin.session.delete(f"{base}/organizations/{gone['id']}").status_code in (200, 204)
    api.assign_member(admin, child["id"], u1.id)
    api.create_site(admin)

    sys1 = api.create_system_user(u1, application_urls=["https://z.example.com", "https://a.example.com"])
    res = u1.session.patch(f"{base}/v2/system-users/{sys1['id']}", json={"username": "改名後"})
    assert res.status_code == 200, res.text
    sys2 = api.create_system_user(u1)
    assert u1.session.delete(f"{base}/v2/system-users/{sys2['id']}").status_code in (200, 204)
    key = api.create_access_key(u1, sys1["id"], description="説明", expires_in=30, expires_in_unit="day")
    api.create_access_key(u1, sys1["id"])
    res = requests.post(f"{base}/v2/temporary-tokens", headers={"Authorization": f"Basic {key['access_key']}"})
    assert res.status_code == 201, res.text
    res = u1.session.post(f"{base}/tokens", json={"usecase": "other-app"})
    assert res.status_code in (200, 201), res.text

    return {"users": [admin, u1, u2], "system_user": sys1["id"], "deleted_system_user": sys2["id"],
            "deleted_organization": gone["id"]}


def import_legacy(src: str, dst: str, *args: str) -> str:
    env = dict(os.environ, DATABASE_URL=dst, LEGACY_DATABASE_URL=src, DB_PG_HOST="")
    out = subprocess.run(
        ["go", "run", "./cmd/server", "import-legacy", *args],
        cwd=ROOT / "backend", env=env, capture_output=True, text=True,
    )
    print(out.stdout)
    if out.returncode != 0:
        print(out.stderr, file=sys.stderr)
        raise SystemExit("import-legacy が失敗しました")
    return out.stdout


def count(cur, table: str) -> int:
    cur.execute(f"SELECT count(*) FROM {table}")
    return cur.fetchone()[0]


def main() -> None:
    stack = AuthStack().start()
    try:
        base = stack.api_url + "/api"
        data = seed(base, AuthApi(base, stack.mailbox), stack.settings)

        db = stack._db
        host, port = db.get_container_host_ip(), db.get_exposed_port(5432)
        src = f"postgres://user:password@{host}:{port}/testdb?sslmode=disable"
        dst = f"postgres://user:password@{host}:{port}/imported?sslmode=disable"
        conn = psycopg2.connect(src)
        conn.autocommit = True
        conn.cursor().execute("CREATE DATABASE imported")
        legacy = conn.cursor()

        import_legacy(src, dst, "-dry-run")
        import_legacy(src, dst)

        cur = psycopg2.connect(dst).cursor()
        pairs = {
            "users": "authentications", "user_profiles": "users", "organizations": "organizations",
            "sites": "sites", "system_users": "system_users", "system_user_access_keys": "system_user_access_keys",
            "temporary_tokens": "temporary_tokens", "sign_in_attempts": "sign_in_trials",
        }
        for new, old in pairs.items():
            assert count(cur, new) == count(legacy, old) > 0, f"{new} と {old} の件数が一致しないか、0 件です"
        assert count(cur, "signing_keys") == count(legacy, "jwk") + count(legacy, "jwk_secret") > 0

        # the passwords set through the API still verify
        for user in data["users"]:
            cur.execute("SELECT password_hash FROM users WHERE id = %s", (user.id,))
            _, scheme, salt, digest = cur.fetchone()[0].split("$")
            assert scheme == "legacy-sha256"
            assert hashlib.sha256((salt + user.password).encode()).hexdigest() == digest, user.email

        cur.execute("SELECT name, application_urls, deleted_at FROM system_users WHERE id = %s", (data["system_user"],))
        name, urls, deleted_at = cur.fetchone()
        assert (name, urls, deleted_at) == ("改名後", ["https://z.example.com", "https://a.example.com"], None)
        cur.execute("SELECT deleted_at IS NOT NULL FROM system_users WHERE id = %s", (data["deleted_system_user"],))
        assert cur.fetchone()[0]
        cur.execute("SELECT deleted_at IS NOT NULL FROM organizations WHERE id = %s", (data["deleted_organization"],))
        assert cur.fetchone()[0]
        cur.execute("SELECT count(*) FROM system_user_access_keys WHERE description = '説明' AND expires_at IS NOT NULL")
        assert cur.fetchone()[0] == 1
        print("OK: Python 版のデータを移せました")
    finally:
        stack.stop()


if __name__ == "__main__":
    main()
