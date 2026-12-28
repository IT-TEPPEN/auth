import os
import socket
import subprocess
import sys
import threading
import time

import pytest
import requests
import teppen_auth_core.app_session
import uvicorn
from fastapi import Depends, FastAPI, Response, Security
from fastapi.testclient import TestClient
from support.api import new_employee_num, unique


@pytest.fixture
def protected(fastauth):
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


def test_user_token_is_checked_with_the_jwks(protected, user, user_token):
    res = protected.get("/v2", headers=bearer(user_token()))

    assert res.status_code == 200, res.text
    body = res.json()
    assert body["user_type"] == "user"
    assert body["id"] == user.id
    assert body["sub"] == str(user.id)
    assert body["email"] == user.email


def test_v1_accepts_a_user_token(protected, user, user_token):
    res = protected.get("/v1", headers=bearer(user_token()))

    assert res.status_code == 200, res.text
    assert res.json()["id"] == user.id


def test_user_token_for_another_app_is_rejected(protected, user_token):
    assert protected.get("/v2", headers=bearer(user_token("app1"))).status_code == 400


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


def test_the_app_is_approved_with_the_key_it_publishes(fastauth, base_url, admin, app, user, serve):
    """The key is replaced and lost under a running app, which goes on once another is approved."""
    web = FastAPI()
    web.include_router(fastauth.auth_setup_router())

    @web.get("/user-name")
    def user_name():
        return fastauth.get_user(user.id).name

    port = serve(web)
    api = f"{base_url}/v3/apps/{app.id}"

    def page():
        return requests.get(f"http://127.0.0.1:{port}/auth-setup", timeout=10).text

    def call_with_a_new_token():
        fastauth.system_user_token.system_user_token.cache_clear()
        return requests.get(f"http://127.0.0.1:{port}/user-name", timeout=10)

    def request():
        res = admin.session.post(f"{api}/approval-requests", json={"repository_url": "https://git.example.com/app"})
        assert res.status_code == 200, res.text
        return f"{api}/approval-requests/{res.json()['approval_request']['id']}"

    def approve(request_url):
        res = admin.session.post(f"{request_url}/approve")
        assert res.status_code == 200, res.text
        return res.json()["approval"]["key_thumbprint"]

    current = admin.session.get(api).json()
    res = admin.session.patch(api, json={"version": current["version"], "url": f"http://host.docker.internal:{port}"})
    assert res.status_code == 200, res.text

    replacement = request()
    assert "承認済み" in page() and "待っています" in page()
    assert call_with_a_new_token().ok
    second = approve(replacement)
    assert call_with_a_new_token().ok  # without a visit to the page
    assert second in page()

    app.key_file.write_text("broken")
    assert "承認前" in page()
    assert call_with_a_new_token().status_code == 500
    third = approve(request())
    assert third in page() and third != second
    assert call_with_a_new_token().ok


def test_without_the_registration_an_auth_app_that_requires_it_refuses(app, user):
    env = {k: v for k, v in os.environ.items() if not k.startswith("AUTH_")}
    code = f"import fastauth; fastauth.get_user({user.id})"
    ran = subprocess.run([sys.executable, "-c", code], env=env, capture_output=True, text=True, timeout=30)

    assert ran.returncode != 0
    assert "AuthenticationServerException" in ran.stderr and "401" in ran.stderr


def test_another_app_calls_the_api_with_its_system_user(fastauth, base_url, admin, app, orders_api, user_token, serve):
    v3 = f"{base_url}/v3"
    grant = {"api_id": orders_api["id"], "scope": "orders:read"}
    res = admin.session.post(f"{v3}/apps/{app.id}/grants", json={**grant, "mode": "system_user"})
    assert res.ok, res.text
    caller = admin.session.post(f"{v3}/system-users", json={"app_id": app.id, "name": "orders-reader"}).json()
    res = admin.session.patch(
        f"{v3}/system-users/{caller['id']}", json={"version": caller["version"], "scopes": [grant]}
    )
    assert res.ok, res.text

    serving = FastAPI()

    @serving.get("/orders")
    def orders(caller: fastauth.Caller = Security(fastauth.get_caller, scopes=["orders:read"])):
        return {"client_id": caller.client_id, "system_user_id": caller.system_user_id, "user_id": caller.user_id}

    @serving.post("/orders")
    def add(caller: fastauth.Caller = Security(fastauth.get_caller, scopes=["orders:write"])):
        return "added"

    @serving.middleware("http")
    async def refuse_the_first(request, call_next):
        seen.append((request.headers["Authorization"], request.headers.get("traceparent"), await request.body()))
        return Response(status_code=401) if len(seen) == 1 else await call_next(request)

    seen = []
    url = f"http://127.0.0.1:{serve(serving)}/orders"
    auth = fastauth.ApiAuth(orders_api["identifier"], system_user_id=caller["id"])
    fastauth.start_trace()

    assert requests.post(url, data=b"order", auth=auth, timeout=10).status_code == 403
    (first, trace, _), (second, _, _) = seen
    assert first != second
    assert seen == [(token, trace, b"order") for token in (first, second)]
    assert trace == fastauth.trace_headers()["traceparent"]

    res = requests.get(url, auth=auth, timeout=10)
    assert res.status_code == 200, res.text
    assert res.json() == {"client_id": app.id, "system_user_id": caller["id"], "user_id": None}

    for_the_auth_app = fastauth.ApiAuth(f"{os.environ['AUTH_ISSUER_URL']}/api")
    assert requests.get(url, auth=for_the_auth_app, timeout=10).status_code == 401
    assert requests.get(url, headers=bearer(user_token()), timeout=10).status_code == 401
    with pytest.raises(fastauth.RefusedByAuthAppException, match="invalid_scope"):
        requests.get(url, auth=fastauth.ApiAuth(orders_api["identifier"]), timeout=10)  # given no scope of it


def test_the_audit_log_has_the_trace_of_the_caller(fastauth, base_url, admin, user):
    trace_id = os.urandom(16).hex()
    app = FastAPI()
    app.add_middleware(fastauth.TraceMiddleware)

    @app.get("/")
    def read():
        fastauth.system_user_token.system_user_token.cache_clear()  # taking a token is what the auth app records
        return fastauth.get_user(user.id).id

    assert TestClient(app).get("/", headers={"traceparent": f"00-{trace_id}-b7ad6b7169203331-01"}).json() == user.id

    res = admin.session.get(f"{base_url}/v3/audit-events", params={"action": "system_user_tokens:issue"})
    assert res.status_code == 200, res.text
    assert trace_id in res.text


def test_a_person_signs_in_to_the_app(fastauth, stack, api, admin, user, monkeypatch):
    org = api.create_organization(admin, name=unique("org"))
    api.assign_member(admin, org["id"], user.id)
    web = FastAPI()
    web.include_router(fastauth.sign_in_router())

    app_url = os.environ["AUTH_APP_URL"]
    browser = TestClient(web, base_url=app_url, follow_redirects=False)
    assert browser.get("/auth/me").status_code == 401

    issuer_url = os.environ["AUTH_ISSUER_URL"]

    def visit_the_auth_app(url):
        """Returns where the auth app sends the person."""
        assert url.startswith(f"{issuer_url}/oauth2/")
        res = user.session.get(url.replace(issuer_url, stack.api_url), allow_redirects=False)
        assert res.status_code == 302, res.text
        return res.headers["Location"]

    def sign_in():
        # The person is signed in to the auth app already: no screen on the way.
        back = visit_the_auth_app(browser.get("/auth/sign-in", params={"return_to": "/orders"}).headers["Location"])
        assert back.startswith(f"{app_url}/auth/callback?"), back
        res = browser.get(back)
        assert (res.status_code, res.headers.get("Location")) == (303, f"{app_url}/orders"), res.text

    sign_in()

    signed_in = browser.get("/auth/me").json()
    assert (signed_in["id"], signed_in["email"], signed_in["phs_number"]) == (user.id, user.email, "1234")
    assert [o["id"] for o in signed_in["organizations"]] == [org["id"]]

    # Asked again at each request now: the app follows what happens at the auth app.
    monkeypatch.setattr(teppen_auth_core.app_session, "_CHECK_AFTER_SECONDS", 0)
    for _ in range(2):
        assert browser.get("/auth/me").json() == signed_in
    assert user.session.delete(f"{stack.api_url}/api/auth/sign-in").ok
    assert browser.get("/auth/me").status_code == 401

    user.session.post(
        f"{stack.api_url}/api/auth/sign-in", json={"email": user.email, "password": user.password}
    ).raise_for_status()
    sign_in()
    next_url = browser.post("/auth/sign-out", headers={"Origin": app_url}).json()["next_url"]
    assert browser.get("/auth/me").status_code == 401
    assert visit_the_auth_app(next_url) == f"{app_url}/"
    to_the_auth_app = browser.get("/auth/sign-in").headers["Location"]
    assert "/sign-in?" in visit_the_auth_app(to_the_auth_app)  # signed out there too
