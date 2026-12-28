"""テスト対象一式（DB・メールサーバー・API）を Testcontainers で起動する。

テストは HTTP だけで API を検証する。TARGET_IMAGE で対象のイメージを選ぶ。
"""

from __future__ import annotations

import base64
import os
import time
from dataclasses import dataclass

import requests
from testcontainers.core.container import DockerContainer
from testcontainers.core.network import Network
from testcontainers.postgres import PostgresContainer

from .mailbox import Mailbox

TARGET_IMAGE = os.getenv("TARGET_IMAGE", "auth:local")
POSTGRES_IMAGE = os.getenv("POSTGRES_IMAGE", "postgres:16")
MAILPIT_IMAGE = os.getenv("MAILPIT_IMAGE", "axllent/mailpit:v1.27")

API_PORT = 8000
STARTUP_TIMEOUT_SECONDS = int(os.getenv("STARTUP_TIMEOUT_SECONDS", "120"))

LOCAL_KMS_KEY = base64.b64encode(bytes(32)).decode()

DB_USER = "user"
DB_PASSWORD = "password"
DB_NAME = "testdb"


@dataclass(frozen=True)
class StackSettings:
    """API に渡す設定値。テストの期待値もここから参照する。"""

    admin_email: str = "admin@example.com"
    admin_password: str = "admin-password"
    jwt_iss: str = "http://api-app:8000"
    access_token_limit_minutes: int = 60
    refresh_token_limit_minutes: int = 3600
    ap_host: str = "auth.example.com"
    # 認証アプリの公開 URL。省くと https://<ap_host>
    issuer_url: str | None = None
    # トークンを発行してよいアプリ（usecase）。テストで使うものだけを許可する
    allowed_application_hosts: tuple[str, ...] = (
        "other_app",
        "app1",
        "app2",
        "app3",
        "app9",
    )
    # 開発の設定で動かす：トークンの署名の鍵を AWS KMS なしで守り、http の URL のアプリを登録できる。
    # テストのプロセスで動かすアプリに、API から http://host.docker.internal:<ポート> でつなぐときにも使う
    development: bool = False
    api_auth_required: bool = False
    oidc_enabled: bool = False
    # 秘密の保管（development も要る）
    secrets_enabled: bool = False

    def api_env(self) -> dict[str, str]:
        # Environment variable names are the API's public settings (README "設定"); keep them stable.
        return {
            "APP_ADMIN_EMAIL": self.admin_email,
            "APP_ADMIN_PASSWORD": self.admin_password,
            "ADMIN_MAILING_LIST": self.admin_email,
            "DB_PG_USER": DB_USER,
            "DB_PG_PASSWORD": DB_PASSWORD,
            "DB_PG_HOST": "db",
            "DB_PG_NAME": DB_NAME,
            "ACCESS_TOKEN_LIMIT": str(self.access_token_limit_minutes),
            "REFRESH_TOKEN_LIMIT": str(self.refresh_token_limit_minutes),
            "SECRET_KEY_LIFESPAN": "3600",
            "JWT_ALGORITHM": "RS256",
            "JWT_ISS": self.jwt_iss,
            "ISSUER_URL": self.issuer_url or f"https://{self.ap_host}",
            "MAIL_FROM": "no-reply@example.com",
            "SMTP_HOST": "mail",
            "SMTP_PORT": "1025",
            "AP_HOST": self.ap_host,
            "ALLOWED_APPLICATION_HOSTS": ",".join(self.allowed_application_hosts),
            "API_AUTH_REQUIRED": "true" if self.api_auth_required else "",
            "OIDC_ENABLED": "true" if self.oidc_enabled else "",
            "SECRETS_ENABLED": "true" if self.secrets_enabled else "",
            **({"APP_ENV": "development", "LOCAL_KMS_KEY": LOCAL_KMS_KEY} if self.development else {}),
        }


class AuthStack:
    def __init__(self, settings: StackSettings | None = None):
        self.settings = settings or StackSettings()
        self._network = Network()
        self._db = (
            PostgresContainer(
                POSTGRES_IMAGE,
                username=DB_USER,
                password=DB_PASSWORD,
                dbname=DB_NAME,
            )
            .with_network(self._network)
            .with_network_aliases("db")
        )
        # API は SMTP で STARTTLS を要求するため、自己署名証明書を自動生成させる
        self._mail = (
            DockerContainer(MAILPIT_IMAGE)
            .with_network(self._network)
            .with_network_aliases("mail")
            .with_env("MP_SMTP_TLS_CERT", "sans:mail")
            .with_env("MP_SMTP_TLS_KEY", "sans:mail")
            .with_exposed_ports(8025)
        )
        self._api = (
            DockerContainer(TARGET_IMAGE)
            .with_network(self._network)
            .with_network_aliases("api-app")
            .with_exposed_ports(API_PORT)
        )
        for key, value in self.settings.api_env().items():
            self._api.with_env(key, value)
        self._api.with_kwargs(extra_hosts={"host.docker.internal": "host-gateway"})

        self.api_url = ""
        self.mailbox: Mailbox | None = None

    def start(self) -> "AuthStack":
        self._network.create()
        try:
            self._db.start()
            self._mail.start()
            self.mailbox = Mailbox(_url_of(self._mail, 8025))
            self.mailbox.wait_until_ready(STARTUP_TIMEOUT_SECONDS)
            self._api.start()
            self.api_url = _url_of(self._api, API_PORT)
            self._wait_for_api()
        except Exception:
            self.stop()
            raise
        return self

    def stop(self) -> None:
        for container in (self._api, self._mail, self._db):
            try:
                container.stop()
            except Exception:
                pass
        try:
            self._network.remove()
        except Exception:
            pass

    @property
    def network(self) -> Network:
        """API と同じネットワーク。テスト用の追加コンテナをつなぐときに使う。"""
        return self._network

    def api_logs(self) -> str:
        stdout, stderr = self._api.get_logs()
        return (stdout + stderr).decode(errors="replace")

    def _wait_for_api(self) -> None:
        deadline = time.monotonic() + STARTUP_TIMEOUT_SECONDS
        url = f"{self.api_url}/api/health-check"
        while time.monotonic() < deadline:
            try:
                if requests.get(url, timeout=2).status_code == 200:
                    return
            except requests.RequestException:
                pass
            time.sleep(0.5)
        raise RuntimeError(
            f"API が {STARTUP_TIMEOUT_SECONDS} 秒以内に起動しませんでした。\n"
            f"--- API のログ ---\n{self.api_logs()}"
        )


def _url_of(container: DockerContainer, port: int) -> str:
    host = container.get_container_host_ip()
    # Cookie の扱いを安定させるため、localhost は IP で指定する
    if host == "localhost":
        host = "127.0.0.1"
    return f"http://{host}:{container.get_exposed_port(port)}"
