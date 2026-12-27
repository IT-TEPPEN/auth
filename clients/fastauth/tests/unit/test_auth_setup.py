import json
import time
from types import SimpleNamespace

import jwt
import pytest
import requests
from fastapi import FastAPI
from fastapi.testclient import TestClient

import fastauth.approval
import fastauth.setup_page
from fastauth import KeyStore, auth_setup_router

URL = "http://auth.example.com/oauth2/device_authorization"
VERIFICATION = "https://auth.example.com/app-registrations?user_code=BCDF-GHJK"


class AuthApp:
    """Answers as the auth app, and keeps what it was sent: (url, form, the key that signed)."""

    def __init__(self):
        self.sent = []
        self.status = (400, {"error": "authorization_pending", "error_description": "not decided"})
        self.start = (200, None)
        self.down = False

    def post(self, url, data, timeout, allow_redirects):
        if self.down:
            raise requests.ConnectionError("refused")
        jwk = jwt.get_unverified_header(data["client_assertion"])["jwk"]
        claims = jwt.decode(
            data["client_assertion"],
            jwt.PyJWK(jwk, "ES256").key,
            algorithms=["ES256"],
            audience="https://auth.example.com",
        )
        assert claims["iss"] == claims["sub"] == data["client_id"] == "app-a1b2c3d4"
        assert set(jwk) == {"kty", "crv", "x", "y"}  # nothing of the private key
        self.sent.append((url, data, jwk))
        code, body = self.status if url.endswith("/status") else self.start
        body = body or {
            "device_code": f"device-{len(self.sent)}",
            "user_code": "BCDF-GHJK",
            "verification_uri": VERIFICATION.split("?")[0],
            "verification_uri_complete": VERIFICATION,
            "expires_in": 600,
            "interval": 5,
        }
        res = requests.Response()
        res.status_code = code
        res._content = json.dumps(body).encode()
        return res


@pytest.fixture
def auth_app(monkeypatch):
    fake = AuthApp()
    monkeypatch.setattr(fastauth.approval.requests, "post", fake.post)
    return fake


@pytest.fixture
def clock(monkeypatch):
    # Only of when to ask: the assertions are checked with the real time.
    clock = SimpleNamespace(now=time.time())
    monkeypatch.setattr(fastauth.approval, "time", SimpleNamespace(time=lambda: clock.now))
    return clock


@pytest.fixture
def stored():
    return {"text": None}


def app_with(stored):
    app = FastAPI()
    app.include_router(
        auth_setup_router(key_store=KeyStore(read=lambda: stored["text"], write=lambda t: stored.update(text=t)))
    )
    return TestClient(app, follow_redirects=False)


@pytest.fixture
def client(stored, auth_app, clock):
    return app_with(stored)


def approved_key(stored):
    return json.loads(stored["text"])["approved_key"]


def test_starting_sends_the_owner_to_the_auth_app(client, auth_app):
    assert "承認を申し込む" in client.get("/auth-setup").text
    assert auth_app.sent == []

    res = client.post("/auth-setup")

    assert (res.status_code, res.headers["location"]) == (303, VERIFICATION)
    assert [url for url, _, _ in auth_app.sent] == [URL]


def test_the_page_waits_and_then_has_the_key_approved(client, auth_app, clock, stored):
    client.post("/auth-setup")
    page = client.get("/auth-setup").text
    assert "承認待ち" in page and VERIFICATION in page and 'http-equiv="refresh"' in page
    assert approved_key(stored) is None

    auth_app.status = (200, {"client_id": "app-a1b2c3d4"})
    clock.now += 10
    page = client.get("/auth-setup").text

    assert "承認済み" in page and 'http-equiv="refresh"' not in page
    (_, _, started), (url, form, asked) = auth_app.sent[0], auth_app.sent[-1]
    assert (url, form["device_code"]) == (URL + "/status", "device-1")
    assert started == asked
    assert "PRIVATE KEY" in approved_key(stored)
    assert "PRIVATE KEY" not in page and "device-1" not in page


def test_processes_together_ask_no_sooner_than_the_interval(client, auth_app, clock, stored):
    client.post("/auth-setup")
    other = app_with(stored)
    for c in (client, other, client):
        c.get("/auth-setup")
    assert len(auth_app.sent) == 2  # the start and one question

    clock.now += 6
    other.get("/auth-setup")
    assert len(auth_app.sent) == 3


def test_starting_again_goes_on_with_the_one_that_waits(client, auth_app):
    client.post("/auth-setup")

    res = client.post("/auth-setup")

    assert res.headers["location"] == VERIFICATION
    assert len(auth_app.sent) == 1


@pytest.mark.parametrize(
    "error, says",
    [("access_denied", "断りました"), ("expired_token", "期限が切れました"), ("invalid_grant", "残っていません")],
)
def test_an_ended_registration_can_be_started_again(client, auth_app, error, says):
    client.post("/auth-setup")
    auth_app.status = (400, {"error": error, "error_description": "ended"})

    page = client.get("/auth-setup").text
    assert says in page and "承認を申し込む" in page

    auth_app.status = (400, {"error": "authorization_pending", "error_description": "not decided"})
    assert client.post("/auth-setup").status_code == 303
    assert says not in client.get("/auth-setup").text


def test_the_approved_key_stays_until_another_is_approved(client, auth_app, clock, stored):
    client.post("/auth-setup")
    auth_app.status = (200, {"client_id": "app-a1b2c3d4"})
    client.get("/auth-setup")
    first = approved_key(stored)

    auth_app.status = (400, {"error": "access_denied", "error_description": "rejected"})
    client.post("/auth-setup")
    assert approved_key(stored) == first
    page = client.get("/auth-setup").text
    assert "断りました" in page and "承認済み" in page
    assert approved_key(stored) == first

    auth_app.status = (200, {"client_id": "app-a1b2c3d4"})
    client.post("/auth-setup")
    client.get("/auth-setup")
    assert approved_key(stored) != first


def test_says_what_is_wrong_when_the_auth_app_refuses_or_does_not_answer(client, auth_app, stored):
    auth_app.start = (401, {"error": "invalid_client", "error_description": "<unknown>"})
    res = client.post("/auth-setup")
    assert res.status_code == 502
    assert "AUTH_APP_ID" in res.text and "invalid_client: &lt;unknown&gt;" in res.text

    auth_app.down = True
    res = client.post("/auth-setup")
    assert res.status_code == 502 and "つながりませんでした" in res.text
    assert stored["text"] is None


def test_a_registration_outlives_an_auth_app_that_is_down(client, auth_app, clock):
    client.post("/auth-setup")
    auth_app.down = True
    res = client.get("/auth-setup")
    assert "つながりませんでした" in res.text and "承認待ち" in res.text

    auth_app.down = False
    auth_app.status = (200, {"client_id": "app-a1b2c3d4"})
    clock.now += 10
    assert "承認済み" in client.get("/auth-setup").text


def test_the_key_of_another_app_is_not_this_apps(client, stored):
    stored["text"] = json.dumps({"app_id": "app-other000", "approved_key": "x"})

    assert "承認前" in client.get("/auth-setup").text


def test_needs_the_settings(monkeypatch):
    monkeypatch.setattr(fastauth.setup_page, "AUTH_APP_ID", None)
    with pytest.raises(Exception, match="AUTH_APP_ID"):
        auth_setup_router(key_store=KeyStore(read=lambda: None, write=lambda text: None))
