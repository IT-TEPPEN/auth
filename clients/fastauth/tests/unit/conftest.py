import json
import os
import sys
from types import ModuleType

import jwt
import pytest
import requests

# fastauth reads these when it is imported, so they are set before any test module imports it.
os.environ["JWKS_ENDPOINT"] = "http://auth.example.com/api/tokens/jwks"
os.environ["HOST_RESOURCE_APP"] = "app.example.com"
os.environ["AUTH_ISSUER_URL"] = "https://auth.example.com"
os.environ["AUTH_APP_ID"] = "app-a1b2c3d4"
os.environ["AUTH_KEY_STORE"] = "app_keys_of_test:key_store"
os.environ["AUTH_SYSTEM_USER_ID"] = "sysuser-a1b2c3d4"
os.environ["AUTH_API_IDENTIFIER"] = "https://auth.example.com/apis/api-a1b2c3d4"

APP_ID = "app-a1b2c3d4"
SYSTEM_USER_ID = "sysuser-a1b2c3d4"


def numbers_of(jwk):
    return jwt.PyJWK(jwk, "ES256").key.public_numbers()


class AuthApp:
    """Answers as the auth app. statuses: of the keys it knows, by their public numbers."""

    def __init__(self):
        self.statuses = {}
        self.refusal = None
        self.down = False
        self.expires_in = 3600
        self.tokens = []  # those it issued

    def set(self, jwk, status):
        self.statuses[numbers_of(jwk)] = status

    def post(self, url, data, headers, timeout, allow_redirects):
        self.headers = headers
        if self.down:
            raise requests.ConnectionError("refused")
        answer = {
            "http://auth.example.com/oauth2/key-status": self._key_status,
            "http://auth.example.com/oauth2/token": self._token,
        }[url](data)
        if self.refusal:
            return response(401, self.refusal)
        return response(400 if "error" in answer else 200, answer)

    def _key_status(self, data):
        assert data["client_id"] == APP_ID
        return {"status": self._status_of_signer(data["client_assertion"], APP_ID)}

    def _token(self, data):
        assert data["grant_type"] == "urn:ietf:params:oauth:grant-type:jwt-bearer"
        assert data["resource"] == "https://auth.example.com/api"
        if self._status_of_signer(data["assertion"], SYSTEM_USER_ID) != "approved":
            return {"error": "invalid_grant", "error_description": "not verified"}
        self.tokens.append(f"token-{len(self.tokens) + 1}")
        return {"access_token": self.tokens[-1], "token_type": "Bearer", "expires_in": self.expires_in}

    def _status_of_signer(self, assertion, subject):
        jwk = jwt.get_unverified_header(assertion)["jwk"]
        assert set(jwk) == {"kty", "crv", "x", "y"}  # nothing of the private key
        claims = jwt.decode(
            assertion, jwt.PyJWK(jwk, "ES256").key, algorithms=["ES256"], audience="https://auth.example.com"
        )
        assert (claims["iss"], claims["sub"]) == (APP_ID, subject)
        return self.statuses.get(numbers_of(jwk), "unknown")


def response(status_code, body):
    res = requests.Response()
    res.status_code = status_code
    res._content = json.dumps(body).encode()
    return res


@pytest.fixture
def auth_app(monkeypatch):
    import fastauth.oauth2

    fake = AuthApp()
    monkeypatch.setattr(fastauth.oauth2.requests, "post", fake.post)
    return fake


@pytest.fixture
def stored():
    return {"text": None}


@pytest.fixture
def app_keys_module(stored, monkeypatch):
    """The module AUTH_KEY_STORE names."""
    from fastauth import KeyStore
    from fastauth.registered_app import registered_app
    from fastauth.request import _token

    module = ModuleType("app_keys_of_test")
    module.key_store = KeyStore(read=lambda: stored["text"], write=lambda t: stored.update(text=t))
    monkeypatch.setitem(sys.modules, "app_keys_of_test", module)
    registered_app.cache_clear()
    _token.cache_clear()
    yield module
    registered_app.cache_clear()
    _token.cache_clear()
