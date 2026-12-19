"""Check that a release can be rolled back to the previous one by the procedure in docs/upgrade.md.

    PREVIOUS_IMAGE=iteppen/auth:1.2.0 TARGET_IMAGE=auth-go:ci python scripts/rollback_check.py

It plays an upgrade and a rollback on one database and checks what operators and users see,
whatever makes the rollback work:

1. the previous version runs and gets data
2. the target version starts on that database (upgrade); the data and the sign-ins remain
3. the rollback procedure (rollback() below) brings the previous version back up; the data
   written before and after the upgrade, and the sign-ins made on the target version, remain
4. the target version starts again (upgrade once more) and sees the data written in between

Rollback is guaranteed from ROLLBACK_SINCE on (ADR-014); with an older PREVIOUS_IMAGE the script
reports that and exits 0.

Needs Docker and requests.
"""

import os
import subprocess
import sys
import time
import uuid

import requests

ROLLBACK_SINCE = (1, 2, 0)

PREVIOUS_IMAGE = os.environ["PREVIOUS_IMAGE"]
TARGET_IMAGE = os.environ["TARGET_IMAGE"]

ADMIN_EMAIL = "admin@example.com"
ADMIN_PASSWORD = "Rollback-check-1"
RUN = uuid.uuid4().hex[:8]
NETWORK = f"rollback-check-{RUN}"
DB = f"rollback-check-db-{RUN}"
APP = f"rollback-check-app-{RUN}"


def docker(*args: str, check: bool = True) -> str:
    out = subprocess.run(["docker", *args], capture_output=True, text=True)
    if check and out.returncode != 0:
        raise SystemExit(f"docker {' '.join(args)}: {out.stderr.strip()}")
    return out.stdout.strip()


def image_version(image: str) -> tuple[int, ...] | None:
    docker("pull", "--quiet", image, check=False)
    label = docker("inspect", "--format", '{{index .Config.Labels "org.opencontainers.image.version"}}', image)
    try:
        return tuple(int(x) for x in label.split("."))
    except ValueError:
        return None


class App:
    """One version of the server on the shared database, as ECS would run it."""

    def __init__(self, image: str):
        self.image = image

    def __enter__(self):
        docker("run", "-d", "--name", APP, "--network", NETWORK, "-p", "127.0.0.1::8000",
               "-e", f"DATABASE_URL=postgres://postgres:pw@{DB}:5432/auth?sslmode=disable",
               "-e", "JWT_ISS=rollback-check", "-e", "ISSUER_URL=https://rollback-check.example",
               "-e", f"APP_ADMIN_EMAIL={ADMIN_EMAIL}",
               "-e", f"APP_ADMIN_PASSWORD={ADMIN_PASSWORD}", "-e", "AP_HOST=http://localhost",
               "-e", "MAIL_FROM=auth@example.com", "-e", "SMTP_HOST=", self.image)
        self.base = None
        for _ in range(240):
            if docker("inspect", "--format", "{{.State.Running}}", APP) != "true":
                self.fail(f"{self.image} が起動しませんでした（止まりました）")
            if self.base is None:
                port = docker("port", APP, "8000").splitlines()[0].rsplit(":", 1)[1]
                self.base = f"http://127.0.0.1:{port}/api"
            try:
                if requests.get(f"{self.base}/health-check", timeout=1).status_code == 200:
                    return self
            except requests.ConnectionError:
                pass
            time.sleep(0.5)
        self.fail(f"{self.image} が 120 秒以内に応答しませんでした")

    def fail(self, message: str):
        print(docker("logs", APP, check=False)[-4000:], file=sys.stderr)
        self.__exit__(None)
        raise SystemExit(message)

    def __exit__(self, *_):
        # docker stop sends SIGTERM, as ECS does when it replaces a task
        docker("stop", APP, check=False)
        docker("rm", APP, check=False)

    def sign_in(self) -> requests.Session:
        s = requests.Session()
        res = s.post(f"{self.base}/auth/sign-in", json={"email": ADMIN_EMAIL, "password": ADMIN_PASSWORD})
        assert res.status_code in (200, 201), ("サインイン", res.status_code, res.text)
        return s

    def create_user(self, admin: requests.Session, email: str) -> None:
        res = admin.post(f"{self.base}/auth/users",
                         json={"email": email, "last_name": "切戻", "first_name": "確認",
                               "employee_num": email[0] + RUN})  # at most 11 characters, unique
        assert res.status_code == 201, ("ユーザーの作成", res.status_code, res.text)

    def check(self, signed_in: list[requests.Session], emails: list[str]) -> None:
        res = requests.get(f"{self.base}/users")
        assert res.status_code == 200, ("ユーザーの一覧", res.status_code, res.text)
        listed = {u["email"] for u in res.json()}
        missing = [e for e in emails if e not in listed]
        assert not missing, f"{self.image}: ユーザーが見つかりません: {missing}"
        for s in signed_in:
            res = requests.get(f"{self.base}/auth/sign-in", cookies=s.cookies)
            assert res.status_code == 200, (f"{self.image}: サインインした状態が続いていません", res.status_code, res.text)


def rollback() -> App:
    """The rollback procedure of docs/upgrade.md: run the previous version's image again.

    If a release needs another procedure, change it here and in docs/upgrade.md together.
    """
    return App(PREVIOUS_IMAGE)


def main() -> None:
    version = image_version(PREVIOUS_IMAGE)
    if version is None or version < ROLLBACK_SINCE:
        since = ".".join(map(str, ROLLBACK_SINCE))
        print(f"省略: 1 つ前の版（{PREVIOUS_IMAGE}）は {since} より前で、切り戻しを保証していません（ADR-014）")
        return

    docker("network", "create", NETWORK)
    try:
        docker("run", "-d", "--name", DB, "--network", NETWORK, "-e", "POSTGRES_PASSWORD=pw",
               "-e", "POSTGRES_DB=auth", "postgres:16-alpine")
        for _ in range(60):
            if docker("exec", DB, "pg_isready", "-U", "postgres", "-d", "auth", check=False).endswith("accepting connections"):
                break
            time.sleep(1)

        with App(PREVIOUS_IMAGE) as app:
            before = app.sign_in()
            app.create_user(before, f"before-{RUN}@example.com")
        print(f"OK: 1 つ前の版（{PREVIOUS_IMAGE}）でデータを作りました")

        with App(TARGET_IMAGE) as app:
            app.check([before], [f"before-{RUN}@example.com"])
            after = app.sign_in()
            app.create_user(after, f"after-{RUN}@example.com")
        print(f"OK: 新しい版（{TARGET_IMAGE}）に更新し、データとサインインが残っています")

        with rollback() as app:
            app.check([before, after], [f"before-{RUN}@example.com", f"after-{RUN}@example.com"])
            app.create_user(app.sign_in(), f"rolled-back-{RUN}@example.com")
        print("OK: 1 つ前の版に戻し、更新の前後に書いたデータと、新しい版でのサインインが残っています")

        with App(TARGET_IMAGE) as app:
            app.check([before, after], [f"before-{RUN}@example.com", f"after-{RUN}@example.com",
                                        f"rolled-back-{RUN}@example.com"])
        print("OK: もう一度新しい版に更新し、戻している間に書いたデータも残っています")
    finally:
        docker("rm", "-f", APP, DB, check=False)
        docker("network", "rm", NETWORK, check=False)


if __name__ == "__main__":
    main()
