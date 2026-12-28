import os
import socket
import subprocess
import sys
import threading
import time

import pytest
import requests
import uvicorn
from fastapi import Depends, FastAPI
from fastapi.testclient import TestClient
from support.api import new_employee_num, unique


@pytest.fixture
def app(fastauth):
    app = FastAPI()

    @app.get("/v2")
    def v2(payload: fastauth.PayloadV2 = Depends(fastauth.decode_v2)):
        return payload.model_dump()

    @app.get("/v1")
    def v1(payload=Depends(fastauth.get_bearer_access_token_decode)):
        return payload.model_dump()

    return TestClient(app)


def bearer(token):
    return {"Authorization": f"Bearer {token}"}


def test_user_token_is_checked_with_the_jwks(app, user, user_token):
    res = app.get("/v2", headers=bearer(user_token()))

    assert res.status_code == 200, res.text
    body = res.json()
    assert body["user_type"] == "user"
    assert body["id"] == user.id
    assert body["sub"] == str(user.id)
    assert body["email"] == user.email


def test_v1_accepts_a_user_token(app, user, user_token):
    res = app.get("/v1", headers=bearer(user_token()))

    assert res.status_code == 200, res.text
    assert res.json()["id"] == user.id


def test_user_token_for_another_app_is_rejected(app, user_token):
    assert app.get("/v2", headers=bearer(user_token("app1"))).status_code == 400


def test_get_user(fastauth, user):
    found = fastauth.get_user(user.id)

    assert found.id == user.id
    assert found.email == user.email
    assert found.phs_number == "1234"


def test_get_user_not_found_is_none(fastauth):
    assert fastauth.get_user(2_000_000_000) is None


def test_get_users_by_ids_and_email(fastauth, api, admin, user):
    other = api.new_user(admin, employee_num=new_employee_num(), phs_number="5678")

    assert sorted(u.id for u in fastauth.get_users(user_ids=[user.id, other.id])) == sorted(
        [user.id, other.id]
    )
    assert [u.id for u in fastauth.get_users(email=user.email)] == [user.id]


def test_get_organization_and_organizations(fastauth, api, admin, user):
    org = api.create_organization(admin, name=unique("org"))
    api.assign_member(admin, org["id"], user.id)

    detail = fastauth.get_organization(org["id"])
    assert detail.name == org["name"]
    assert [u.id for u in detail.users] == [user.id]
    assert org["id"] in {o.id for o in fastauth.get_organizations()}


@pytest.fixture
def serve():
    """Serves an app where the auth app's container reaches it: returns the port."""
    servers = []

    def start(app) -> int:
        # Every interface: the container comes from the Docker network's side.
        listener = socket.create_server(("0.0.0.0", 0))
        server = uvicorn.Server(uvicorn.Config(app, log_level="warning"))
        thread = threading.Thread(target=server.run, kwargs={"sockets": [listener]}, daemon=True)
        thread.start()
        servers.append((server, thread))
        deadline = time.monotonic() + 10
        while not server.started and time.monotonic() < deadline:
            time.sleep(0.05)
        assert server.started
        return listener.getsockname()[1]

    yield start
    for server, thread in servers:
        server.should_exit = True
        thread.join(10)


def test_the_app_is_approved_with_the_key_it_publishes(fastauth, tmp_path, base_url, admin, app_id, serve):
    store = tmp_path / "key.json"
    app = FastAPI()
    app.include_router(fastauth.auth_setup_router(key_store=fastauth.file_key_store(store)))
    port = serve(app)
    api = f"{base_url}/v3/apps/{app_id}"

    def page():
        return requests.get(f"http://127.0.0.1:{port}/auth-setup", timeout=10).text

    def request_and_approve():
        res = admin.session.post(f"{api}/approval-requests", json={"repository_url": "https://git.example.com/app"})
        assert res.status_code == 200, res.text
        assert "待っています" in page()
        request_id = res.json()["approval_request"]["id"]
        res = admin.session.post(f"{api}/approval-requests/{request_id}/approve")
        assert res.status_code == 200, res.text
        text = page()
        assert "承認済み" in text and res.json()["approval"]["key_thumbprint"] in text
        return res.json()["approval"]["key_thumbprint"]

    current = admin.session.get(api).json()
    res = admin.session.patch(
        api, json={"version": current["version"], "url": f"http://host.docker.internal:{port}"}
    )
    assert res.status_code == 200, res.text
    assert "承認前" in page()

    first = request_and_approve()
    second = request_and_approve()  # replaces the key
    store.write_text("broken")
    assert "承認前" in page()
    third = request_and_approve()

    assert len({first, second, third}) == 3


def test_a_batch_is_approved_with_the_key_its_owner_pastes(fastauth, tmp_path, base_url, admin):
    res = admin.session.post(f"{base_url}/v3/apps", json={"name": "batch"})
    assert res.status_code == 201, res.text
    app_id = res.json()["id"]
    (tmp_path / "batch.py").write_text("from fastauth import file_key_store\nkey_store = file_key_store('app-key.json')\n")
    env = {**os.environ, "AUTH_APP_ID": app_id, "PYTHONPATH": str(tmp_path)}
    del env["HOST_RESOURCE_APP"]

    def run(command):
        return subprocess.run(
            [sys.executable, "-m", "fastauth", command, "batch:key_store"],
            cwd=tmp_path, env=env, capture_output=True, text=True, timeout=30,
        )

    assert run("status").returncode == 1
    printed = run("public-key")
    assert printed.returncode == 0, printed.stderr
    requests_url = f"{base_url}/v3/apps/{app_id}/approval-requests"
    res = admin.session.post(
        requests_url, json={"repository_url": "https://git.example.com/batch", "public_key": printed.stdout}
    )
    assert res.status_code == 200, res.text
    assert "承認待ち" in run("status").stdout
    res = admin.session.post(f"{requests_url}/{res.json()['approval_request']['id']}/approve")
    assert res.status_code == 200, res.text

    status = run("status")

    assert status.returncode == 0, status.stderr
    assert res.json()["approval"]["key_thumbprint"] in status.stdout
