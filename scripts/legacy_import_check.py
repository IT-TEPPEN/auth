"""Create data through the Python version's API and check that import-legacy copies it.

The integration test uses hand-written rows; this script checks the formats the Python version
actually stores (ID formats, datetime strings, ...). It then starts the Go version on the imported
database and checks the cutover: passwords and tokens issued by the Python version keep working.

    API_TESTER_DIR=../authentication/api-tester python scripts/legacy_import_check.py

It also checks the import at startup (LEGACY_DATABASE_URL) the same way.

TARGET_IMAGE picks the Python version (default: api-tester's). Versions before 0.0.13 (production
runs 0.0.12) have no system users; the script then skips them.

Needs api-tester's requirements, psycopg2-binary, Go and Docker.
"""

import base64
import hashlib
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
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

    # a signed-in browser and an application that keeps tokens across the cutover
    viewer = api.sign_in(u2.email, u2.password)
    res = u1.session.post(f"{base}/tokens", json={"usecase": "app1"})
    assert res.status_code in (200, 201), res.text
    res = requests.post(f"{base}/tokens/refresh", json={"usecase": "app1"},
                        headers={"Authorization": f"Bearer {res.json()['refresh_token']}"})
    assert res.status_code in (200, 201), res.text
    app_tokens = res.json()

    root = api.create_organization(admin, name="本社")
    child = api.create_organization(admin, name="子組織", parent=root["id"])
    gone = api.create_organization(admin, name="削除する組織", parent=root["id"])
    assert admin.session.delete(f"{base}/organizations/{gone['id']}").status_code in (200, 204)
    api.assign_member(admin, child["id"], u1.id)
    api.create_site(admin)

    data = {"users": [admin, u1, u2], "deleted_organization": gone["id"], "viewer": viewer, "app_tokens": app_tokens}
    if requests.get(f"{base}/v2/system-users").status_code == 404:
        print("system users: none in this Python version")
        return data

    sys1 = api.create_system_user(u1, application_urls=["https://z.example.com", "https://a.example.com"])
    res = u1.session.patch(f"{base}/v2/system-users/{sys1['id']}", json={"username": "改名後"})
    assert res.status_code == 200, res.text
    sys2 = api.create_system_user(u1)
    assert u1.session.delete(f"{base}/v2/system-users/{sys2['id']}").status_code in (200, 204)
    key = api.create_access_key(u1, sys1["id"], description="説明", expires_in=30, expires_in_unit="day")
    api.create_access_key(u1, sys1["id"])
    res = requests.post(f"{base}/v2/temporary-tokens", headers={"Authorization": f"Basic {key['access_key']}"})
    assert res.status_code == 201, res.text
    return {**data, "system_user": sys1["id"], "deleted_system_user": sys2["id"]}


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


def free_port() -> int:
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def kid(token: str) -> str:
    header = token.split(".")[0]
    return json.loads(base64.urlsafe_b64decode(header + "=" * (-len(header) % 4)))["kid"]


class GoServer:
    """The Go version on dst, with the Python version's settings."""

    def __init__(self, dst: str, settings, legacy: str | None = None):
        self.port = free_port()
        env = dict(os.environ, **settings.api_env())
        for k in ("DB_PG_HOST", "DB_PG_USER", "DB_PG_PASSWORD", "DB_PG_NAME"):
            env.pop(k, None)
        env.update(DATABASE_URL=dst, PORT=str(self.port), FRONTEND_DIR="", SMTP_HOST="", LEGACY_DATABASE_URL=legacy or "")
        work = Path(tempfile.mkdtemp())
        # a built binary, not "go run": stopping "go run" leaves the server running
        subprocess.run(["go", "build", "-o", str(work / "server"), "./cmd/server"], cwd=ROOT / "backend", check=True)
        self.log = open(work / "server.log", "w+")
        self.proc = subprocess.Popen([str(work / "server")], env=env, stdout=self.log, stderr=subprocess.STDOUT)
        self.base = f"http://127.0.0.1:{self.port}/api"

    def __enter__(self):
        try:
            for _ in range(240):
                if self.proc.poll() is not None:
                    raise SystemExit("Go 版が止まりました")
                try:
                    if requests.get(f"{self.base}/health-check", timeout=1).status_code == 200:
                        return self
                except requests.ConnectionError:
                    pass
                time.sleep(0.5)
            raise SystemExit("Go 版が起動しません")
        except BaseException:
            self.__exit__(*sys.exc_info())
            raise

    def output(self) -> str:
        self.log.flush()
        self.log.seek(0)
        return self.log.read()

    def __exit__(self, exc_type, *_):
        if exc_type is not None:
            print(self.output()[-4000:], file=sys.stderr)
        self.proc.terminate()
        self.proc.wait()
        self.log.close()


def check_cutover(base: str, data: dict, cur) -> None:
    """Passwords and tokens issued by the Python version keep working on the Go version."""
    viewer = data["viewer"]
    access = viewer.session.cookies.get("access_token")
    refresh = viewer.session.cookies.get("refresh_token")
    res = requests.get(f"{base}/auth/sign-in", cookies={"access_token": access, "refresh_token": refresh})
    assert res.status_code == 200 and res.json()["id"] == viewer.id, ("access token", res.status_code, res.text)
    res = requests.post(f"{base}/auth/refresh", cookies={"refresh_token": refresh})
    assert res.status_code == 201, ("refresh token", res.status_code, res.text)

    app = data["app_tokens"]
    res = requests.get(f"{base}/auth/sign-in-from-token", params={"usecase": "app1"},
                       headers={"Authorization": f"Bearer {app['access_token']}"})
    assert res.status_code == 200, ("application access token", res.status_code, res.text)
    res = requests.post(f"{base}/tokens/refresh", json={"usecase": "app1"},
                        headers={"Authorization": f"Bearer {app['refresh_token']}"})
    assert res.status_code == 200, ("application refresh token", res.status_code, res.text)

    kids = {k["kid"] for k in requests.get(f"{base}/tokens/jwks").json()["keys"]}
    assert kid(app["access_token"]) in kids, "JWKS に移行前の鍵がありません"

    user = data["users"][1]
    res = requests.post(f"{base}/auth/sign-in", json={"email": user.email, "password": user.password})
    assert res.status_code in (200, 201), ("password", res.status_code, res.text)
    cur.execute("SELECT password_hash FROM users WHERE id = %s", (user.id,))
    assert cur.fetchone()[0].startswith("$argon2id$"), "サインインしてもパスワードが保存し直されていません"


def connect(url: str):
    conn = psycopg2.connect(url)
    conn.autocommit = True
    return conn.cursor()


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

        cur = connect(dst)
        has_system_users = "system_user" in data
        pairs = {
            "users": "authentications", "user_profiles": "users", "organizations": "organizations",
            "sites": "sites", "sign_in_attempts": "sign_in_trials",
        }
        if has_system_users:
            pairs |= {"system_users": "system_users", "system_user_access_keys": "system_user_access_keys",
                      "temporary_tokens": "temporary_tokens"}
        for new, old in pairs.items():
            assert count(cur, new) == count(legacy, old) > 0, f"{new} と {old} の件数が一致しないか、0 件です"
        assert count(cur, "signing_keys") == count(legacy, "jwk") + count(legacy, "jwk_secret") > 0

        # the passwords set through the API still verify
        for user in data["users"]:
            cur.execute("SELECT password_hash FROM users WHERE id = %s", (user.id,))
            _, scheme, salt, digest = cur.fetchone()[0].split("$")
            assert scheme == "legacy-sha256"
            assert hashlib.sha256((salt + user.password).encode()).hexdigest() == digest, user.email

        cur.execute("SELECT deleted_at IS NOT NULL FROM organizations WHERE id = %s", (data["deleted_organization"],))
        assert cur.fetchone()[0]
        if has_system_users:
            cur.execute("SELECT name, application_urls, deleted_at FROM system_users WHERE id = %s", (data["system_user"],))
            name, urls, deleted_at = cur.fetchone()
            assert (name, urls, deleted_at) == ("改名後", ["https://z.example.com", "https://a.example.com"], None)
            cur.execute("SELECT deleted_at IS NOT NULL FROM system_users WHERE id = %s", (data["deleted_system_user"],))
            assert cur.fetchone()[0]
            cur.execute("SELECT count(*) FROM system_user_access_keys WHERE description = '説明' AND expires_at IS NOT NULL")
            assert cur.fetchone()[0] == 1
        print("OK: Python 版のデータを移せました")

        with GoServer(dst, stack.settings) as server:
            check_cutover(server.base, data, cur)
        print("OK: 移行前のパスワードとトークンが Go 版で使えます（import-legacy）")

        # The same cutover with LEGACY_DATABASE_URL: the server imports at startup.
        auto = f"postgres://user:password@{host}:{port}/auto?sslmode=disable"
        legacy.execute("CREATE DATABASE auto")
        auto_cur = connect(auto)
        with GoServer(auto, stack.settings, legacy=src) as server:
            assert "Python 版のデータを移しました" in server.output(), "起動時にデータを移していません"
            for table in pairs:
                assert count(auto_cur, table) == count(legacy, pairs[table]), f"{table} の件数が一致しません（起動時の移行）"
            check_cutover(server.base, data, auto_cur)
        with GoServer(auto, stack.settings, legacy=src) as server:
            assert "移行先にデータがあるため行いません" in server.output(), "2 回目の起動で移行を飛ばしていません"
        print("OK: 起動時のデータの移行（LEGACY_DATABASE_URL）でも同じように使え、2 回目の起動では移行しません")
    finally:
        stack.stop()


if __name__ == "__main__":
    main()
