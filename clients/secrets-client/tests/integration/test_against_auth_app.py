"""Runs the built library against the auth app image, started the same way as apitest (Testcontainers).

TARGET_IMAGE picks the image (default auth:local, built from the repository root).
"""

import json
import re
import subprocess
import sys
from pathlib import Path

import pytest

LIBRARY = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(LIBRARY.parents[1] / "apitest"))

from support.api import AuthApi  # noqa: E402
from support.stack import AuthStack, StackSettings  # noqa: E402


def ok(res):
    assert res.ok, res.text
    return res.json()


@pytest.fixture(scope="module")
def stack():
    s = AuthStack(StackSettings(development=True, secrets_enabled=True))
    s.start()
    yield s
    s.stop()


@pytest.fixture(scope="module")
def admin(stack):
    api = AuthApi(f"{stack.api_url}/api", stack.mailbox)
    return api.sign_in(stack.settings.admin_email, stack.settings.admin_password).session


@pytest.fixture(scope="module")
def v3(stack):
    return f"{stack.api_url}/api/v3"


@pytest.fixture(scope="module")
def app(admin, v3, tmp_path_factory):
    """An approved app whose key was made with the command in the README."""
    directory = tmp_path_factory.mktemp("app")
    command = re.search(r"^node -e '\n.*?^'$", (LIBRARY / "README.md").read_text(), re.S | re.M).group()
    made = subprocess.run(["bash", "-c", command], cwd=directory, capture_output=True, text=True, check=True)
    app_id = ok(admin.post(f"{v3}/apps", json={"name": "batch"}))["id"]
    requests_url = f"{v3}/apps/{app_id}/approval-requests"
    request = ok(
        admin.post(requests_url, json={"repository_url": "https://git.example.com/batch", "public_key": made.stdout})
    )
    ok(admin.post(f"{requests_url}/{request['approval_request']['id']}/approve"))
    ok(
        admin.post(
            f"{v3}/apps/{app_id}/grants", json={"api_id": "api-secrets", "scope": "secrets:read", "mode": "system_user"}
        )
    )
    return {"id": app_id, "key_file": str(directory / "app-key.pem")}


@pytest.fixture(scope="module")
def system_user_id(admin, v3, app):
    user = ok(admin.post(f"{v3}/system-users", json={"app_id": app["id"], "name": "batch"}))
    scopes = [{"api_id": "api-secrets", "scope": "secrets:read"}]
    ok(admin.patch(f"{v3}/system-users/{user['id']}", json={"version": user["version"], "scopes": scopes}))
    return user["id"]


@pytest.fixture(scope="module")
def group_id(admin, v3, system_user_id):
    group = ok(admin.post(f"{v3}/groups", json={"name": "決済チーム"}))["id"]
    ok(admin.post(f"{v3}/groups/{group}/system-users", json={"system_user_id": system_user_id}))
    return group


@pytest.fixture(scope="module")
def item(admin, v3, group_id):
    return ok(
        admin.post(
            f"{v3}/secrets",
            json={
                "group_id": group_id, "kind": "generic", "name": "決済 API", "usage": "system",
                "attributes": {"url": "https://pay.example"}, "secrets": {"token": "pay-s3cret"},
            },
        )
    )


@pytest.fixture
def take_out(stack, app, system_user_id):
    def run(item, system_user_id=system_user_id):
        options = {
            "address": stack.api_url, "issuerUrl": f"https://{stack.settings.ap_host}", "appId": app["id"],
            "systemUserId": system_user_id, "keyFile": app["key_file"], "item": item,
        }
        done = subprocess.run(
            ["node", str(Path(__file__).with_name("take_out.mjs")), json.dumps(options)],
            capture_output=True, text=True, timeout=30,
        )
        assert done.returncode == 0, done.stderr
        return json.loads(done.stdout)

    return run


def test_takes_out_by_id_and_by_condition(take_out, item):
    want = {
        "id": item["id"], "version": 1, "kind": "generic", "attributes": {"url": "https://pay.example"},
        "expiresAt": None, "secrets": {"token": "pay-s3cret"},
    }
    assert take_out(item["id"]) == want
    assert take_out({"kind": "generic", "attributes": {"url": "https://pay.example"}}) == want


def test_tells_why_it_was_refused(take_out, item):
    refused = take_out({"kind": "generic", "attributes": {"url": "https://stock.example"}})
    assert (refused["name"], refused["status"], refused["code"]) == ("TakeOutRefusedError", 404, "USE017")
    assert refused["requestId"]

    refused = take_out(item["id"], system_user_id="sysuser-unknown1")
    assert (refused["name"], refused["status"], refused["error"]) == ("TokenRefusedError", 400, "invalid_grant")
