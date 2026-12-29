import json
import os
import socket
import sqlite3
import subprocess
import time
from contextlib import closing, contextmanager
from dataclasses import dataclass
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread
from typing import Callable, Dict, Iterator, List, Optional
from urllib.parse import parse_qs, urlsplit

import pytest
import requests
from gate import Gate
from support.api import AuthApi, TestUser, new_employee_num
from support.stack import AuthStack, StackSettings

SAMPLE = os.environ.get("SAMPLE", "fastapi")
CHECK_AFTER_SECONDS = 300
# Whether the library has authorize, by which one API serves people, other apps and system users. The
# others follow (C2-2 of docs/roadmap.md).
HAS_AUTHORIZE = SAMPLE in ("fastapi", "flask", "dash", "hono", "express", "nest")
# Whether it can call other apps as a system user of its own.
HAS_API_AUTH = SAMPLE in ("fastapi", "flask", "dash")


def ok(res: requests.Response) -> dict:
    assert res.ok, res.text
    return res.json()


@pytest.fixture(scope="session")
def _open_gate():
    gate = Gate()
    stack = AuthStack(StackSettings(development=True, oidc_enabled=True, issuer_url=gate.url)).start()
    gate.open_to(stack.api_url)
    yield gate, stack
    gate.close()
    stack.stop()


@pytest.fixture
def gate(_open_gate) -> Iterator[Gate]:
    yield _open_gate[0]
    _open_gate[0].reset()


@pytest.fixture(scope="session")
def api(_open_gate) -> AuthApi:
    gate, stack = _open_gate
    return AuthApi(f"{gate.url}/api", stack.mailbox)


@pytest.fixture(scope="session")
def admin(api, _open_gate) -> TestUser:
    settings = _open_gate[1].settings
    return api.sign_in(settings.admin_email, settings.admin_password)


@pytest.fixture
def user(api, admin) -> TestUser:
    return api.new_user(admin, employee_num=new_employee_num(), phs_number="1234")


class Sessions:
    """Where the sample app keeps who is signed in."""

    def __init__(self, path: Path):
        self.path = path
        self._run("CREATE TABLE app_sessions (key text PRIMARY KEY, value text NOT NULL, expires_at real NOT NULL)")

    def read_all(self) -> Dict[str, dict]:
        return {key: json.loads(value) for key, value in self._run("SELECT key, value FROM app_sessions")}

    def clear(self) -> None:
        self._run("DELETE FROM app_sessions")

    def let_pass(self, seconds: float) -> None:
        """Makes every session as old as it will be in seconds."""
        for key, value in self.read_all().items():
            aged = {**value, "checked_at": value["checked_at"] - seconds, "expires_at": value["expires_at"] - seconds}
            self._run("UPDATE app_sessions SET value = ? WHERE key = ?", json.dumps(aged), key)

    def change(self, **values: object) -> None:
        for key, value in self.read_all().items():
            self._run("UPDATE app_sessions SET value = ? WHERE key = ?", json.dumps({**value, **values}), key)

    def _run(self, statement: str, *values: str) -> List[tuple]:
        with closing(sqlite3.connect(self.path, timeout=10)) as db, db:
            return db.execute(statement, values).fetchall()


@dataclass(frozen=True)
class SampleApp:
    """Two processes of one app, as behind a load balancer."""

    url: str  # the first process, which browsers see
    other_url: str
    sessions: Sessions
    app_id: str
    api_id: str
    api_identifier: str


def _free_port() -> int:
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


@contextmanager
def _running(ports: List[int], env: Dict[str, str]) -> Iterator[None]:
    start = Path(__file__).parent / "samples" / SAMPLE / "start.sh"
    processes = [subprocess.Popen([start], env={**os.environ, **env, "PORT": str(port)}) for port in ports]
    try:
        deadline = time.monotonic() + 60
        for port, process in zip(ports, processes):
            while True:
                assert process.poll() is None, "the sample app has ended"
                assert time.monotonic() < deadline, "the sample app does not start"
                try:
                    socket.create_connection(("127.0.0.1", port), timeout=1).close()
                    break
                except OSError:
                    time.sleep(0.1)
        yield
    finally:
        for process in processes:
            process.terminate()
        for process in processes:
            process.wait(timeout=10)


@pytest.fixture(scope="session")
def stock_api(_open_gate, admin) -> dict:
    """The API of another app, which the sample calls as the person signed in."""
    v3 = f"{_open_gate[0].url}/api/v3"
    app_id = ok(admin.session.post(f"{v3}/apps", json={"name": "在庫"}))["id"]
    scopes = [{"name": name, "description": name, "grant_policy": "on_request"} for name in ("items:read", "items:write")]
    return ok(admin.session.post(f"{v3}/apis", json={"app_id": app_id, "name": "在庫", "scopes": scopes}))


class StockApp:
    """The app of stock_api. Keeps the tokens it was called with, and refuses the first refuses of them."""

    def __init__(self) -> None:
        self.tokens: List[str] = []
        self.refuses = 0
        app = self

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:
                app.tokens.append(self.headers.get("Authorization", "").removeprefix("Bearer "))
                self.send_response(401 if len(app.tokens) <= app.refuses else 200)
                self.end_headers()
                self.wfile.write(b'{"items": 3}')

            def log_message(self, *_) -> None:
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.url = f"http://127.0.0.1:{self.server.server_port}/items"
        Thread(target=self.server.serve_forever, daemon=True).start()


@pytest.fixture(scope="session")
def _stock_app() -> Iterator[StockApp]:
    app = StockApp()
    yield app
    app.server.shutdown()


@pytest.fixture
def stock_app(_stock_app) -> StockApp:
    _stock_app.tokens.clear()
    _stock_app.refuses = 0
    return _stock_app


@pytest.fixture(scope="session")
def run_sample(_open_gate, admin, stock_api, _stock_app, tmp_path_factory) -> Callable:
    """Registers an app at app_url and runs the sample as that app."""
    issuer_url = _open_gate[0].url

    @contextmanager
    def run(app_url: Optional[str] = None, may_read_stock: bool = True) -> Iterator[SampleApp]:
        ports = [_free_port(), _free_port()]
        app_url = app_url or f"http://127.0.0.1:{ports[0]}"
        apps = f"{issuer_url}/api/v3/apps"
        app_id = ok(admin.session.post(apps, json={"name": "見本"}))["id"]
        settings = {
            "client_type": "confidential",
            "redirect_uris": [f"{app_url}/auth/callback"],
            "post_logout_redirect_uris": [f"{app_url}/"],
        }
        ok(admin.session.post(f"{apps}/{app_id}/sso", json=settings))
        secret = {"name": "contract", "expires_in_days": 1}
        used = [("api-selfauth", "own-organization:read"), *([(stock_api["id"], "items:read")] if may_read_stock else [])]
        for api_id, scope in used:
            grant = {"api_id": api_id, "scope": scope, "mode": "delegated"}
            ok(admin.session.post(f"{apps}/{app_id}/grants", json=grant))
        scopes = [
            {"name": name, "description": name, "grant_policy": "on_request"} for name in ("orders:read", "orders:write")
        ]
        api = ok(admin.session.post(f"{issuer_url}/api/v3/apis", json={"app_id": app_id, "name": "注文", "scopes": scopes}))
        sessions = Sessions(tmp_path_factory.mktemp("sample") / "sessions.db")
        env = {
            "AUTH_ISSUER_URL": issuer_url,
            "AUTH_APP_ID": app_id,
            "AUTH_CLIENT_SECRET": ok(admin.session.post(f"{apps}/{app_id}/sso/client-secrets", json=secret))["value"],
            "AUTH_APP_URL": app_url,
            "AUTH_API_IDENTIFIER": api["identifier"],
            "STOCK_API": stock_api["identifier"],
            "STOCK_URL": _stock_app.url,
            "SESSION_DB": str(sessions.path),
            "KEY_FILE": str(sessions.path.with_name("app-key.json")),
            "NO_PROXY": "127.0.0.1",
        }
        with _running(ports, env):
            yield SampleApp(
                url=f"http://127.0.0.1:{ports[0]}",
                other_url=f"http://127.0.0.1:{ports[1]}",
                sessions=sessions,
                app_id=app_id,
                api_id=api["id"],
                api_identifier=api["identifier"],
            )

    return run


@pytest.fixture(scope="session")
def _sample(run_sample):
    with run_sample() as sample:
        yield sample


@pytest.fixture
def sample(_sample, gate) -> Iterator[SampleApp]:
    yield _sample
    _sample.sessions.clear()


class Browser:
    """The browser of user, who is signed in to the auth app."""

    def __init__(self, sample: SampleApp, gate: Gate, user: TestUser):
        self.sample, self.issuer_url, self.session = sample, gate.url, user.session

    def get(self, path: str, **options) -> requests.Response:
        return self.session.get(f"{self.sample.url}{path}", allow_redirects=False, **options)

    def post(self, path: str, origin: Optional[str]) -> requests.Response:
        headers = {} if origin is None else {"Origin": origin}
        return self.session.post(f"{self.sample.url}{path}", headers=headers, allow_redirects=False)

    def ask_to_sign_in(self, return_to: str = "/", decision: str = "allow") -> str:
        """Returns where the auth app sends the browser back to."""
        res = self.get("/auth/sign-in", params={"return_to": return_to})
        assert res.status_code in (302, 303), res.text
        return self.visit_the_auth_app(res.headers["Location"], decision)

    def visit_the_auth_app(self, url: str, decision: str = "allow") -> str:
        """Returns where the auth app sends the browser."""
        assert url.startswith(f"{self.issuer_url}/oauth2/"), url
        url = self._redirected(url)
        if "/consent?" in url:
            request = parse_qs(urlsplit(url).query)["authorization_request"][0]
            decide = f"{self.issuer_url}/api/v3/authorization-requests/{request}/{decision}"
            assert self.session.post(decide).ok
            url = self._redirected(f"{self.issuer_url}/oauth2/authorize/callback?id={request}")
        return url

    def sign_in(self, return_to: str = "/") -> requests.Response:
        return self.session.get(self.ask_to_sign_in(return_to), allow_redirects=False)

    def _redirected(self, url: str) -> str:
        res = self.session.get(url, allow_redirects=False)
        assert res.status_code in (302, 303), res.text
        return res.headers["Location"]


@pytest.fixture
def browser(sample, gate, user) -> Browser:
    return Browser(sample, gate, user)
