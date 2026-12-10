import time

import jwt
import pytest
from cryptography.hazmat.primitives.asymmetric import rsa
from fastapi import Depends, FastAPI
from fastapi.testclient import TestClient

from fastauth import PayloadV2, decode_v2, get_bearer_access_token_decode

AUDIENCE = "app.example.com"

KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
OTHER_KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)


class FakeJWKClient:
    """Stands in for jwt.PyJWKClient: returns KEY, or raises `error`."""

    error: Exception | None = None

    def __init__(self, url):
        self.url = url

    def get_signing_key_from_jwt(self, token):
        if FakeJWKClient.error is not None:
            raise FakeJWKClient.error
        return type("SigningKey", (), {"key": KEY.public_key()})()


@pytest.fixture(autouse=True)
def fake_jwks(monkeypatch):
    FakeJWKClient.error = None
    monkeypatch.setattr(jwt, "PyJWKClient", FakeJWKClient)


@pytest.fixture
def client():
    app = FastAPI()

    @app.get("/v2")
    def v2(payload: PayloadV2 = Depends(decode_v2)):
        return payload.model_dump()

    @app.get("/v1")
    def v1(payload=Depends(get_bearer_access_token_decode)):
        return payload.model_dump()

    return TestClient(app)


def user_claims(**overrides):
    now = int(time.time())
    claims = {
        "id": 12,
        "employee_num": "00000000012",
        "name": "試験 太郎",
        "last_name": "試験",
        "first_name": "太郎",
        "phs_number": None,
        "email": "taro@example.com",
        "validated": True,
        "is_admin": False,
        "initialized": True,
        "organization_id": None,
        "organization_name": None,
        "organization_full_name": None,
        "iss": "http://auth.example.com",
        "aud": AUDIENCE,
        "iat": now,
        "exp": now + 600,
    }
    claims.update(overrides)
    return claims


def system_user_claims(**overrides):
    now = int(time.time())
    claims = {
        "sub": "0f1e2d3c-0000-0000-0000-000000000001",
        "user_type": "system_user",
        "token_type": "access_token",
        "name": "batch",
        "owner_id": 12,
        "jti": "jti-1",
        "iss": "http://auth.example.com",
        "aud": ["https://app.example.com"],
        "iat": now,
        "exp": now + 600,
    }
    claims.update(overrides)
    return claims


def sign(claims, key=KEY):
    return jwt.encode(claims, key, algorithm="RS256")


def bearer(token):
    return {"Authorization": f"Bearer {token}"}


def test_user_token_is_a_user_payload(client):
    res = client.get("/v2", headers=bearer(sign(user_claims())))

    assert res.status_code == 200
    body = res.json()
    assert body["user_type"] == "user"
    assert body["sub"] == "12"
    assert body["email"] == "taro@example.com"


def test_system_user_token_is_a_system_user_payload(client):
    res = client.get("/v2", headers=bearer(sign(system_user_claims())))

    assert res.status_code == 200
    body = res.json()
    assert body["user_type"] == "system_user"
    assert body["sub"] == "0f1e2d3c-0000-0000-0000-000000000001"
    assert body["owner_id"] == 12


def test_v1_accepts_a_user_token(client):
    res = client.get("/v1", headers=bearer(sign(user_claims())))

    assert res.status_code == 200
    assert res.json()["id"] == 12


def test_no_token_is_401(client):
    assert client.get("/v2").status_code == 401


def test_expired_token_is_401(client):
    past = int(time.time()) - 3600
    res = client.get("/v2", headers=bearer(sign(user_claims(iat=past - 600, exp=past))))

    assert res.status_code == 401


def test_token_for_another_app_is_400(client):
    res = client.get("/v2", headers=bearer(sign(user_claims(aud="other.example.com"))))

    assert res.status_code == 400


def test_token_signed_by_another_key_is_400(client):
    res = client.get("/v2", headers=bearer(sign(user_claims(), key=OTHER_KEY)))

    assert res.status_code == 400


def test_unreachable_jwks_is_500(client):
    FakeJWKClient.error = jwt.PyJWKClientConnectionError("connection refused")

    assert client.get("/v2", headers=bearer(sign(user_claims()))).status_code == 500


def test_key_missing_from_jwks_is_401(client):
    FakeJWKClient.error = jwt.PyJWKClientError("no matching key")

    assert client.get("/v2", headers=bearer(sign(user_claims()))).status_code == 401

