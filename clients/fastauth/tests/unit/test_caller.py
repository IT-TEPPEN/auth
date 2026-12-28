import json
import time
from types import SimpleNamespace

import jwt
import pytest
import requests
from cryptography.hazmat.primitives.asymmetric import rsa
from fastapi import Depends, FastAPI, Security
from fastapi.testclient import TestClient

import fastauth.caller
import teppen_auth_core.issuer_keys
from conftest import response
from fastauth import Caller, get_caller
from fastauth.issuer_keys import issuer_keys

KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
OTHER_KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
JWKS_URL = "http://auth.example.com/.well-known/jwks.json"


def jwk(key, kid):
    return {**json.loads(jwt.algorithms.RSAAlgorithm.to_jwk(key.public_key())), "kid": kid, "alg": "RS256", "use": "sig"}


@pytest.fixture
def issuer(monkeypatch):
    """The auth app's JWKS: what it serves, and how often it was asked."""
    issuer = SimpleNamespace(keys=[jwk(KEY, "k1")], asked=0, down=False)
    clock = SimpleNamespace(now=1000.0)
    issuer.clock = clock

    def get(url, headers, timeout, allow_redirects):
        assert url == JWKS_URL
        issuer.asked += 1
        if issuer.down:
            raise requests.ConnectionError("refused")
        return response(200, {"keys": issuer.keys})

    monkeypatch.setattr(teppen_auth_core.issuer_keys.requests, "get", get)
    monkeypatch.setattr(teppen_auth_core.issuer_keys, "time", SimpleNamespace(monotonic=lambda: clock.now))
    issuer_keys.cache_clear()
    yield issuer
    issuer_keys.cache_clear()


@pytest.fixture
def client(issuer):
    app = FastAPI()

    @app.get("/orders")
    def orders(caller: Caller = Security(get_caller, scopes=["orders:read"])):
        return {**vars(caller), "scopes": sorted(caller.scopes)}

    @app.post("/orders")
    def add(caller: Caller = Security(get_caller, scopes=["orders:read", "orders:write"])):
        return "added"

    @app.get("/forgotten")
    def forgotten(caller: Caller = Depends(get_caller)):
        return "open"

    return TestClient(app, raise_server_exceptions=False)


def token(key=KEY, header=None, algorithm="RS256", **claims):
    now = int(time.time())
    claims = {
        "iss": "https://auth.example.com",
        "sub": "sysuser-a1b2c3d4",
        "client_id": "app-caller00",
        "aud": "https://auth.example.com/apis/api-a1b2c3d4",
        "scope": "orders:read items:read",
        "iat": now,
        "exp": now + 600,
        "jti": "jti-1",
        **claims,
    }
    return jwt.encode(
        {k: v for k, v in claims.items() if v is not None},
        key,
        algorithm=algorithm,
        headers={k: v for k, v in {"typ": "at+jwt", "kid": "k1", **(header or {})}.items() if v is not None},
    )


def call(client, token, method="GET", path="/orders"):
    return client.request(method, path, headers={"Authorization": f"Bearer {token}"})


def test_tells_who_calls(client):
    res = call(client, token())
    assert res.status_code == 200, res.text
    assert res.json() == {
        "client_id": "app-caller00",
        "user_id": None,
        "system_user_id": "sysuser-a1b2c3d4",
        "scopes": ["items:read", "orders:read"],
        "jti": "jti-1",
    }

    for_a_person = call(client, token(sub="12")).json()
    assert (for_a_person["user_id"], for_a_person["system_user_id"]) == (12, None)


@pytest.mark.parametrize(
    "refused",
    [
        pytest.param(lambda: "x", id="not a JWT"),
        pytest.param(lambda: token(key=OTHER_KEY), id="signed by another"),
        pytest.param(lambda: token(header={"kid": "k2"}), id="unknown key"),
        pytest.param(lambda: token(header={"kid": None}), id="no key named"),
        pytest.param(lambda: token(header={"typ": "JWT"}), id="an ID token"),
        pytest.param(lambda: token(key="x" * 32, algorithm="HS256"), id="another algorithm"),
        pytest.param(lambda: token(key=None, algorithm="none"), id="no signature"),
        pytest.param(lambda: token(exp=int(time.time()) - 31), id="expired"),
        pytest.param(lambda: token(iss="https://other.example.com"), id="another issuer"),
        pytest.param(lambda: token(aud="https://auth.example.com/api"), id="another API"),
        pytest.param(lambda: token(sub="app-caller00"), id="sub of neither kind"),
        pytest.param(lambda: token(sub="0"), id="no user"),
        pytest.param(lambda: token(scope=["orders:read"]), id="scope not a string"),
        *(
            pytest.param(lambda claim=claim: token(**{claim: None}), id=f"without {claim}")
            for claim in ("iss", "sub", "aud", "exp", "iat", "jti", "client_id")
        ),
    ],
)
def test_refuses_what_is_not_a_token_for_this_api(client, refused):
    res = call(client, refused())

    assert res.status_code == 401
    assert res.headers["WWW-Authenticate"] == 'Bearer error="invalid_token"'


def test_asks_for_a_token(client):
    res = client.get("/orders")

    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, "Bearer")


@pytest.mark.parametrize("scope", ["orders:read", "orders:write", "orders:read orders:writer", None])
def test_needs_all_the_scopes(client, scope):
    res = call(client, token(scope=scope), "POST")

    assert res.status_code == 403
    assert res.headers["WWW-Authenticate"] == 'Bearer error="insufficient_scope", scope="orders:read orders:write"'
    assert call(client, token(scope="orders:write orders:read"), "POST").status_code == 200


def test_an_operation_without_scopes_is_closed(client):
    assert call(client, token(), path="/forgotten").status_code == 500


def test_follows_the_keys_without_asking_for_each_token(client, issuer):
    for _ in range(3):
        assert call(client, token()).status_code == 200
        assert call(client, token(header={"kid": "made-up"})).status_code == 401
    assert issuer.asked == 1

    issuer.keys = [jwk(KEY, "k1"), jwk(OTHER_KEY, "k2")]
    issuer.clock.now += 60
    assert call(client, token(key=OTHER_KEY, header={"kid": "k2"})).status_code == 200
    assert issuer.asked == 2

    issuer.keys = [jwk(OTHER_KEY, "k2")]
    issuer.clock.now += 3600
    assert call(client, token()).status_code == 401  # the auth app withdrew the key


def test_does_not_let_in_without_the_keys(client, issuer):
    issuer.down = True
    for _ in range(2):
        assert call(client, token()).status_code == 503
    assert issuer.asked == 1

    issuer.down = False
    issuer.clock.now += 5
    assert call(client, token()).status_code == 200

    issuer.down = True
    issuer.clock.now += 60
    assert call(client, token(header={"kid": "k2"})).status_code == 401
    assert call(client, token()).status_code == 200  # the keys still hold
    issuer.clock.now += 3600
    assert call(client, token()).status_code == 503


def test_needs_the_settings(client, monkeypatch):
    monkeypatch.setattr(fastauth.caller, "AUTH_API_IDENTIFIER", None)

    assert call(client, token()).status_code == 500
