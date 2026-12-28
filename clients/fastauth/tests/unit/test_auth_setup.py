import json
import logging

import jwt
import pytest
import requests
from fastapi import FastAPI
from fastapi.testclient import TestClient

import fastauth.key_status
import fastauth.setup_page
from fastauth import KeyStore, auth_setup_router
from fastauth.app_key import AppKey

APP_ID = "app-a1b2c3d4"


def numbers_of(jwk):
    return jwt.PyJWK(jwk, "ES256").key.public_numbers()


class AuthApp:
    """Answers as the auth app. statuses: of the keys it knows, by their public numbers."""

    def __init__(self):
        self.statuses = {}
        self.refusal = None
        self.down = False

    def set(self, jwk, status):
        self.statuses[numbers_of(jwk)] = status

    def post(self, url, data, timeout, allow_redirects):
        if self.down:
            raise requests.ConnectionError("refused")
        assert url == "http://auth.example.com/oauth2/key-status"
        jwk = jwt.get_unverified_header(data["client_assertion"])["jwk"]
        claims = jwt.decode(
            data["client_assertion"],
            jwt.PyJWK(jwk, "ES256").key,
            algorithms=["ES256"],
            audience="https://auth.example.com",
        )
        assert claims["iss"] == claims["sub"] == data["client_id"] == APP_ID
        assert set(jwk) == {"kty", "crv", "x", "y"}  # nothing of the private key
        res = requests.Response()
        res.status_code = 401 if self.refusal else 200
        res._content = json.dumps(
            self.refusal or {"status": self.statuses.get(numbers_of(jwk), "unknown")}
        ).encode()
        return res


@pytest.fixture
def auth_app(monkeypatch):
    fake = AuthApp()
    monkeypatch.setattr(fastauth.key_status.requests, "post", fake.post)
    return fake


@pytest.fixture
def stored():
    return {"text": None}


@pytest.fixture
def client(stored, auth_app):
    app = FastAPI()
    app.include_router(
        auth_setup_router(key_store=KeyStore(read=lambda: stored["text"], write=lambda t: stored.update(text=t)))
    )
    return TestClient(app, follow_redirects=False)


def published(client):
    res = client.get("/auth-setup/jwks.json")
    assert res.status_code == 200
    (jwk,) = res.json()["keys"]
    assert set(jwk) == {"kty", "crv", "x", "y"}
    return jwk


def approve(client, auth_app):
    jwk = published(client)
    auth_app.set(jwk, "approved")
    client.get("/auth-setup")
    return jwk


def approved_key(stored):
    return AppKey.from_pem(json.loads(stored["text"])["approved_key"]).public_jwk()


def test_before_the_request_it_leads_to_the_auth_app(client):
    page = client.get("/auth-setup").text

    assert "承認前" in page and f"https://auth.example.com/apps/{APP_ID}" in page


def test_the_page_waits_and_then_the_key_is_approved(client, auth_app, stored):
    jwk = published(client)
    auth_app.set(jwk, "requested")
    page = client.get("/auth-setup").text
    assert "承認待ち" in page and 'http-equiv="refresh"' in page
    assert json.loads(stored["text"])["approved_key"] is None

    auth_app.set(jwk, "approved")
    page = client.get("/auth-setup").text

    assert "承認済み" in page and 'http-equiv="refresh"' not in page
    assert approved_key(stored) == jwk
    assert "PRIVATE KEY" not in page


@pytest.mark.parametrize("status", ["unknown", "requested", "rejected", "expired"])
def test_visits_do_not_change_the_key_to_be_approved(client, auth_app, status):
    jwk = published(client)
    auth_app.set(jwk, status)

    client.get("/auth-setup")

    assert published(client) == jwk


@pytest.mark.parametrize("status, says", [("rejected", "断りました"), ("expired", "期限が切れました")])
def test_says_how_the_request_ended(client, auth_app, status, says):
    auth_app.set(published(client), status)

    page = client.get("/auth-setup").text

    assert says in page and "承認前" in page


def test_the_approved_key_stays_until_another_is_approved(client, auth_app, stored):
    first = approve(client, auth_app)

    second = published(client)
    assert second != first
    for status, says in (("requested", "待っています"), ("rejected", "断りました")):
        auth_app.set(second, status)
        page = client.get("/auth-setup").text
        assert "承認済み" in page and says in page
        assert approved_key(stored) == first

    approve(client, auth_app)
    assert approved_key(stored) == second


def test_after_the_approval_is_withdrawn_a_new_key_is_requested(client, auth_app):
    first = approve(client, auth_app)
    auth_app.statuses.clear()

    page = client.get("/auth-setup").text

    assert "承認前" in page and "使えなくなっています" in page
    assert published(client) != first


SECRET = "-----BEGIN PRIVATE KEY----- broken"


@pytest.mark.parametrize(
    "text",
    [
        "",
        "{",
        "[]",
        "{}",
        json.dumps({"app_id": APP_ID, "approved_key": SECRET, "next_key": None}),
        json.dumps({"app_id": APP_ID, "approved_key": 1, "next_key": None}),
        json.dumps({"app_id": "app-other000", "approved_key": None, "next_key": None}),
    ],
)
def test_goes_on_with_a_new_key_when_the_stored_ones_cannot_be_used(client, auth_app, stored, text, caplog):
    stored["text"] = text
    with caplog.at_level(logging.ERROR):
        assert "承認前" in client.get("/auth-setup").text
    assert bool(caplog.records) == bool(text)
    assert SECRET not in caplog.text

    jwk = approve(client, auth_app)

    assert approved_key(stored) == jwk


def test_publishes_no_key_the_store_did_not_keep(auth_app):
    app = FastAPI()
    app.include_router(auth_setup_router(key_store=KeyStore(read=lambda: None, write=lambda text: None)))

    res = TestClient(app, raise_server_exceptions=False).get("/auth-setup/jwks.json")

    assert res.status_code == 500


def test_says_what_is_wrong_when_the_auth_app_refuses_or_does_not_answer(client, auth_app, stored):
    published(client)
    before = stored["text"]
    auth_app.refusal = {"error": "invalid_client", "error_description": "<unknown>"}
    page = client.get("/auth-setup").text
    assert "AUTH_APP_ID" in page and "invalid_client: &lt;unknown&gt;" in page

    auth_app.refusal = None
    auth_app.down = True
    assert "つながりませんでした" in client.get("/auth-setup").text
    assert stored["text"] == before


def test_needs_the_settings(monkeypatch):
    monkeypatch.setattr(fastauth.setup_page, "AUTH_APP_ID", None)
    with pytest.raises(Exception, match="AUTH_APP_ID"):
        auth_setup_router(key_store=KeyStore(read=lambda: None, write=lambda text: None))
