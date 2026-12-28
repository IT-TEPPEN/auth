"""Runs fastauth against the auth app image, started the same way as apitest (Testcontainers).

TARGET_IMAGE picks the image (default auth:local, built from the repository root).
"""

import importlib
import os
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

import pytest
import requests

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "apitest"))

from support.api import AuthApi, TestUser, new_employee_num  # noqa: E402
from support.stack import AuthStack, StackSettings  # noqa: E402

# A usecase the stack allows (StackSettings.allowed_application_hosts): user tokens for it have
# aud "other_app", and fastauth accepts "other_app", "http://other_app" and "https://other_app".
RESOURCE_APP = "other_app"
# Where browsers reach the app that people sign in to.
APP_URL = "http://app.example.com"


@pytest.fixture(scope="session")
def stack():
    s = AuthStack(StackSettings(development=True, api_auth_required=True, oidc_enabled=True)).start()
    yield s
    s.stop()


SESSIONS_OF_APP = """
from fastauth import SessionStore

texts = {}

def replace(key, old, new):
    if texts.get(key) != old:
        return False
    texts[key] = new
    return True

session_store = SessionStore(
    read=texts.get,
    add=lambda key, text, expires_at: texts.update({key: text}),
    replace=replace,
    delete=lambda key: texts.pop(key, None),
)
"""


@dataclass(frozen=True)
class RegisteredApp:
    """An app without a URL on the auth app, which admin owns, approved with the commands of fastauth."""

    id: str
    env: dict  # its settings
    key_file: Path

    def run(self, command: str) -> subprocess.CompletedProcess:
        return subprocess.run(
            [sys.executable, "-m", "fastauth", command],
            env={**os.environ, **self.env}, capture_output=True, text=True, timeout=30,
        )


def ok(res):
    assert res.ok, res.text
    return res.json()


@pytest.fixture(scope="session")
def app(stack, admin, tmp_path_factory):
    v3 = f"{stack.api_url}/api/v3"
    app_id = ok(admin.session.post(f"{v3}/apps", json={"name": "fastauth"}))["id"]
    directory = tmp_path_factory.mktemp("app")
    key_file = directory / "app-key.json"
    (directory / "keys_of_app.py").write_text(
        f"from fastauth import file_key_store\nkey_store = file_key_store({str(key_file)!r})\n"
    )
    (directory / "sessions_of_app.py").write_text(SESSIONS_OF_APP)
    sys.path.insert(0, str(directory))
    app = RegisteredApp(
        id=app_id,
        env={
            "JWKS_ENDPOINT": f"{stack.api_url}/api/tokens/jwks",
            "AUTH_ISSUER_URL": f"https://{stack.settings.ap_host}",
            "AUTH_APP_ID": app_id,
            "AUTH_KEY_STORE": "keys_of_app:key_store",
            "PYTHONPATH": str(directory),
        },
        key_file=key_file,
    )

    assert app.run("status").returncode == 1
    printed = app.run("public-key")
    assert printed.returncode == 0, printed.stderr
    requests_url = f"{v3}/apps/{app_id}/approval-requests"
    request = ok(
        admin.session.post(
            requests_url, json={"repository_url": "https://git.example.com/app", "public_key": printed.stdout}
        )
    )
    assert "承認待ち" in app.run("status").stdout
    approved = ok(admin.session.post(f"{requests_url}/{request['approval_request']['id']}/approve"))
    status = app.run("status")
    assert status.returncode == 0, status.stderr
    assert approved["approval"]["key_thumbprint"] in status.stdout
    return app


@pytest.fixture(scope="session")
def system_user_id(stack, admin, app):
    """A system user of the app, which may read users and organizations."""
    v3 = f"{stack.api_url}/api/v3"
    scopes = []
    for scope in ("users:read", "organizations:read"):
        grant = ok(
            admin.session.post(
                f"{v3}/apps/{app.id}/grants", json={"api_id": "api-selfauth", "scope": scope, "mode": "system_user"}
            )
        )
        if grant["status"] == "requested":
            assert admin.session.post(f"{v3}/grants/{grant['id']}/approve").ok
        scopes.append({"api_id": "api-selfauth", "scope": scope})
    user = ok(admin.session.post(f"{v3}/system-users", json={"app_id": app.id, "name": "batch"}))
    ok(admin.session.patch(f"{v3}/system-users/{user['id']}", json={"version": user["version"], "scopes": scopes}))
    return user["id"]


@pytest.fixture(scope="session")
def orders_api(stack, admin):
    """The API of another app."""
    v3 = f"{stack.api_url}/api/v3"
    serving = ok(admin.session.post(f"{v3}/apps", json={"name": "orders"}))
    scopes = [
        {"name": name, "description": name, "grant_policy": "on_request"} for name in ("orders:read", "orders:write")
    ]
    return ok(admin.session.post(f"{v3}/apis", json={"app_id": serving["id"], "name": "orders", "scopes": scopes}))


@pytest.fixture(scope="session")
def client_secret(stack, admin, app):
    """The app's single sign-on, set up by its owner."""
    sso = f"{stack.api_url}/api/v3/apps/{app.id}/sso"
    settings = {
        "client_type": "confidential",
        "redirect_uris": [f"{APP_URL}/auth/callback"],
        "post_logout_redirect_uris": [f"{APP_URL}/"],
    }
    ok(admin.session.post(sso, json=settings))
    grant = {"api_id": "api-selfauth", "scope": "own-organization:read", "mode": "delegated"}
    ok(admin.session.post(f"{stack.api_url}/api/v3/apps/{app.id}/grants", json=grant))
    return ok(admin.session.post(f"{sso}/client-secrets", json={"name": "test", "expires_in_days": 1}))["value"]


@pytest.fixture(scope="session")
def fastauth(app, system_user_id, orders_api, client_secret):
    # fastauth reads its settings when it is imported, so it is imported once the app is registered.
    # The process is both apps: the one that calls, and the one that serves orders_api.
    os.environ.update(
        app.env,
        HOST_RESOURCE_APP=RESOURCE_APP,
        AUTH_SYSTEM_USER_ID=system_user_id,
        AUTH_API_IDENTIFIER=orders_api["identifier"],
        AUTH_CLIENT_SECRET=client_secret,
        AUTH_APP_URL=APP_URL,
        AUTH_SESSION_STORE="sessions_of_app:session_store",
    )
    return importlib.import_module("fastauth")


@pytest.fixture(scope="session")
def base_url(stack):
    return f"{stack.api_url}/api"


@pytest.fixture(scope="session")
def api(stack, base_url):
    return AuthApi(base_url, stack.mailbox)


@pytest.fixture(scope="session")
def admin(api, stack) -> TestUser:
    return api.sign_in(stack.settings.admin_email, stack.settings.admin_password)


@pytest.fixture
def user(api, admin) -> TestUser:
    return api.new_user(admin, employee_num=new_employee_num(), phs_number="1234")


@pytest.fixture
def user_token(base_url, user):
    def issue(usecase=RESOURCE_APP):
        res = user.session.post(f"{base_url}/tokens", json={"usecase": usecase})
        assert res.status_code == 200, res.text
        return res.json()["access_token"]

    return issue


@pytest.fixture
def anonymous():
    with requests.Session() as session:
        yield session
