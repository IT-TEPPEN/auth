import json
import os
import sys
from types import ModuleType, SimpleNamespace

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
os.environ["AUTH_CLIENT_SECRET"] = "auth_cs_secret"
os.environ["AUTH_APP_URL"] = "https://app.example.com"
os.environ["AUTH_SESSION_STORE"] = "app_sessions_of_test:session_store"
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
        self.resources = []  # the APIs they were asked for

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
        self.resources.append(data["resource"])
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
    res._content_consumed = True
    return res


@pytest.fixture
def auth_app(monkeypatch):
    import teppen_auth_core.oauth2

    fake = AuthApp()
    # Only where the auth app is called: the tests post with requests themselves.
    monkeypatch.setattr(
        teppen_auth_core.oauth2, "requests", SimpleNamespace(post=fake.post, RequestException=requests.RequestException)
    )
    return fake


@pytest.fixture
def stored():
    return {"text": None}


@pytest.fixture
def app_keys_module(stored, monkeypatch):
    """The module AUTH_KEY_STORE names."""
    from fastauth import KeyStore
    from fastauth.registered_app import registered_app
    from fastauth.system_user_token import system_user_token

    module = ModuleType("app_keys_of_test")
    module.key_store = KeyStore(read=lambda: stored["text"], write=lambda t: stored.update(text=t))
    monkeypatch.setitem(sys.modules, "app_keys_of_test", module)
    registered_app.cache_clear()
    system_user_token.cache_clear()
    yield module
    registered_app.cache_clear()
    system_user_token.cache_clear()


@pytest.fixture
def approve(app_keys_module, auth_app):
    """Has the app's next key approved; the app does not know yet."""
    from fastauth.registered_app import registered_app

    def approve():
        keys = registered_app().keys
        keys.make_next()
        auth_app.statuses.clear()
        auth_app.set(keys.next().public_jwk(), "approved")

    return approve


@pytest.fixture
def api(monkeypatch):
    """The API that is called: gives the answers in order, and keeps what it was asked."""
    api = SimpleNamespace(answers=[], calls=[])

    def send(adapter, request, **kwargs):
        body = request.body.read() if hasattr(request.body, "read") else request.body
        api.calls.append(SimpleNamespace(url=request.url, headers=dict(request.headers), body=body, options=kwargs))
        res = api.answers.pop(0)
        res.request, res.url, res.connection = request, request.url, adapter
        return res

    monkeypatch.setattr(requests.adapters.HTTPAdapter, "send", send)
    return api


def tokens_sent(api):
    return [call.headers.get("Authorization") for call in api.calls]


@pytest.fixture
def app_sessions_module(app_keys_module, monkeypatch):
    """The module AUTH_SESSION_STORE names: nobody is signed in."""
    from fastauth import SessionStore
    from fastauth.authorization import _authorizer
    from fastauth.sign_in import sign_in

    module = ModuleType("app_sessions_of_test")
    module.session_store = SessionStore(
        read=lambda key: None, add=lambda *_: None, replace=lambda *_: False, delete=lambda key: None
    )
    monkeypatch.setitem(sys.modules, "app_sessions_of_test", module)
    sign_in.cache_clear()
    _authorizer.cache_clear()
    yield module
    sign_in.cache_clear()
    _authorizer.cache_clear()
