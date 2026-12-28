import json
import os

import jwt
import pytest
import requests

# fastauth reads these when it is imported, so they are set before any test module imports it.
os.environ["JWKS_ENDPOINT"] = "http://auth.example.com/api/tokens/jwks"
os.environ["HOST_RESOURCE_APP"] = "app.example.com"
os.environ["AUTH_ISSUER_URL"] = "https://auth.example.com"
os.environ["AUTH_APP_ID"] = "app-a1b2c3d4"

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
    import fastauth.key_status

    fake = AuthApp()
    monkeypatch.setattr(fastauth.key_status.requests, "post", fake.post)
    return fake


@pytest.fixture
def stored():
    return {"text": None}
