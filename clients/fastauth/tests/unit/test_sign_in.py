import json
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor
from types import ModuleType, SimpleNamespace
from urllib.parse import parse_qs, parse_qsl, urlsplit

import jwt
import pytest
import requests
from authlib.oauth2.rfc7636 import create_s256_code_challenge
from cryptography.hazmat.primitives.asymmetric import rsa
from fastapi import Depends, FastAPI
from fastapi.testclient import TestClient

import fastauth.app_session
import fastauth.sign_in
from conftest import response
from fastauth import SessionStore, SignedInUser, get_signed_in_user, sign_in_router
from fastauth.issuer_keys import issuer_keys

KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
APP = "https://app.example.com"
COOKIE = "__Host-fastauth_app-a1b2c3d4"
PERSON = {
    "sub": "12",
    "email": "taro@example.com",
    "email_verified": True,
    "name": "試験 太郎",
    "family_name": "試験",
    "given_name": "太郎",
    "employee_num": "00000000012",
}


class Provider:
    """Answers as the auth app's OIDC endpoints. A replaced refresh token stops the sign-in."""

    def __init__(self):
        self.person = dict(PERSON)
        self.id_token = {}  # changes to its claims
        self.id_token_header = {}
        self.signs_with = KEY
        self.refusal = None
        self.down = set()
        self.signed_in = True
        self.refreshed = 0
        self.asked = None
        self._refresh_token = None
        self._lock = threading.Lock()

    def authorize(self, url):
        """The person signs in: returns where they are sent back to."""
        parts = urlsplit(url)
        assert f"{parts.scheme}://{parts.netloc}{parts.path}" == "https://auth.example.com/oauth2/authorize"
        self.asked = dict(parse_qsl(parts.query))
        assert self.asked["code_challenge_method"] == "S256"
        assert set(self.asked["scope"].split()) == {"openid", "profile", "email", "own-organization:read"}
        return f"{self.asked['redirect_uri']}?code=code-1&state={self.asked['state']}"

    def send(self, adapter, request, **kwargs):
        path = urlsplit(request.url).path
        if path in self.down:
            raise requests.ConnectionError("refused")
        res = {
            "/.well-known/jwks.json": self._jwks,
            "/oauth2/token": self._token,
            "/oauth2/userinfo": self._userinfo,
        }[path](request)
        res.request, res.url, res.connection = request, request.url, adapter
        return res

    def _jwks(self, request):
        jwk = json.loads(jwt.algorithms.RSAAlgorithm.to_jwk(KEY.public_key()))
        return response(200, {"keys": [{**jwk, "kid": "k1", "alg": "RS256", "use": "sig"}]})

    def _token(self, request):
        assert request.headers["Authorization"].startswith("Basic ")
        form = {name: values[0] for name, values in parse_qs(request.body).items()}
        if self.refusal:
            return response(400, {"error": self.refusal})
        with self._lock:
            if form["grant_type"] == "authorization_code":
                assert form["redirect_uri"] == self.asked["redirect_uri"]
                assert create_s256_code_challenge(form["code_verifier"]) == self.asked["code_challenge"]
                if form["code"] != "code-1":
                    return response(400, {"error": "invalid_grant"})
            else:
                self.refreshed += 1
                if not self.signed_in or form["refresh_token"] != self._refresh_token:
                    self.signed_in = False
                    return response(400, {"error": "invalid_grant"})
                time.sleep(0.05)
            self._refresh_token = f"refresh-{self.refreshed}"
        now = int(time.time())
        claims = {
            "iss": "https://auth.example.com",
            "aud": "app-a1b2c3d4",
            "sub": self.person["sub"],
            "nonce": self.asked["nonce"],
            "iat": now,
            "exp": now + 600,
            **self.id_token,
        }
        return response(
            200,
            {
                "access_token": "access",
                "token_type": "Bearer",
                "expires_in": 3600,
                "refresh_token": self._refresh_token,
                "id_token": jwt.encode(
                    {k: v for k, v in claims.items() if v is not None},
                    self.signs_with,
                    algorithm="RS256",
                    headers={"typ": "JWT", "kid": "k1", **self.id_token_header},
                ),
            },
        )

    def _userinfo(self, request):
        assert request.headers["Authorization"] == "Bearer access"
        return response(200, self.person)


@pytest.fixture
def provider(monkeypatch):
    provider = Provider()
    monkeypatch.setattr(requests.adapters.HTTPAdapter, "send", lambda self, r, **kw: provider.send(self, r, **kw))
    return provider


@pytest.fixture
def clock(monkeypatch):
    clock = SimpleNamespace(ahead=0.0)
    monkeypatch.setattr(
        fastauth.app_session,
        "time",
        SimpleNamespace(time=lambda: time.time() + clock.ahead, monotonic=time.monotonic, sleep=time.sleep),
    )
    return clock


@pytest.fixture
def stored(monkeypatch):
    """What the app's SessionStore holds."""
    stored, lock = {}, threading.Lock()

    def replace(key, old, new):
        with lock:
            if stored.get(key) != old:
                return False
            stored[key] = new
            return True

    module = ModuleType("app_sessions_of_test")
    module.session_store = SessionStore(
        read=stored.get,
        add=lambda key, text, expires_at: stored.update({key: text}),
        replace=replace,
        delete=lambda key: stored.pop(key, None),
    )
    monkeypatch.setitem(sys.modules, "app_sessions_of_test", module)
    return stored


@pytest.fixture
def browser(provider, stored, clock):
    fastauth.sign_in._sign_in.cache_clear()
    issuer_keys.cache_clear()
    app = FastAPI()
    app.include_router(sign_in_router())

    @app.get("/me")
    def me(user: SignedInUser = Depends(get_signed_in_user)):
        return vars(user)

    @app.post("/orders")
    def order(user: SignedInUser = Depends(get_signed_in_user)):
        return "ordered"

    yield TestClient(app, base_url=APP, follow_redirects=False)
    fastauth.sign_in._sign_in.cache_clear()
    issuer_keys.cache_clear()


def sign_in(browser, provider, return_to="/"):
    res = browser.get("/auth/sign-in", params={"return_to": return_to})
    assert res.status_code == 303
    return browser.get(provider.authorize(res.headers["Location"]))


def test_signs_a_person_in(browser, provider, stored):
    assert browser.get("/me").status_code == 401

    res = sign_in(browser, provider, "/orders?page=2#top")

    assert (res.status_code, res.headers["Location"]) == (303, f"{APP}/orders?page=2#top")
    session = next(c for c in res.headers.get_list("Set-Cookie") if c.startswith(f"{COOKIE}="))
    assert all(attribute in session for attribute in ("HttpOnly", "Secure", "SameSite=lax", "Path=/"))
    assert browser.get("/me").json() == {
        "id": 12,
        "email": "taro@example.com",
        "name": "試験 太郎",
        "last_name": "試験",
        "first_name": "太郎",
        "employee_num": "00000000012",
        "phs_number": None,
        "organizations": None,
    }
    assert list(browser.cookies) == [COOKIE]  # nothing is left of the sign-in under way
    assert browser.cookies[COOKIE] not in str(stored)  # who reads the store cannot take the session over


@pytest.mark.parametrize(
    "return_to",
    ["https://evil.example.com", "//evil.example.com", "/\\evil.example.com", "/\t/evil.example.com", "javascript:x", ""],
)
def test_does_not_lead_to_another_site(browser, provider, return_to):
    assert sign_in(browser, provider, return_to).headers["Location"] == f"{APP}/"


def test_two_tabs_sign_in_at_the_same_time(browser, provider, stored):
    first, second = (browser.get("/auth/sign-in").headers["Location"] for _ in range(2))

    for url in (first, second):
        assert browser.get(provider.authorize(url)).status_code == 303
    assert len(stored) == 1  # the later one took the place of the one before


def test_only_the_browser_that_asked_comes_back(browser, provider, stored):
    back = provider.authorize(browser.get("/auth/sign-in").headers["Location"])
    browser.cookies.clear()

    for url in (back, back.replace("state=", "state=x"), f"{APP}/auth/callback"):
        assert browser.get(url).status_code == 400
    assert stored == {}


@pytest.mark.parametrize(
    "wrong",
    [
        {"id_token": {"nonce": "another"}},
        {"id_token": {"nonce": None}},
        {"id_token": {"aud": "app-another0"}},
        {"id_token": {"iss": "https://other.example.com"}},
        {"id_token": {"exp": 1}},
        {"id_token": {"sub": "13"}},  # not whom userinfo is about
        {"id_token_header": {"typ": "at+jwt"}},
        {"id_token_header": {"kid": "k2"}},
        {"signs_with": rsa.generate_private_key(public_exponent=65537, key_size=2048)},
        {"refusal": "invalid_client"},
        {"down": {"/oauth2/token"}},
        {"down": {"/oauth2/userinfo"}},
        {"down": {"/.well-known/jwks.json"}},
    ],
)
def test_signs_nobody_in_with_a_wrong_answer(browser, provider, stored, wrong):
    for name, value in wrong.items():
        setattr(provider, name, value)

    res = sign_in(browser, provider, "/orders")

    assert res.status_code == 400
    assert "/auth/sign-in?return_to=%2Forders" in res.text
    assert stored == {}


def test_says_when_the_person_refused(browser, provider):
    provider.authorize(browser.get("/auth/sign-in").headers["Location"])

    res = browser.get(f"/auth/callback?error=access_denied&state={provider.asked['state']}")

    assert res.status_code == 400
    assert "許可されませんでした" in res.text


def test_a_page_of_another_app_cannot_write(browser, provider):
    sign_in(browser, provider)

    assert browser.post("/orders", headers={"Origin": APP}).status_code == 200
    for origin in ("https://other.example.com", "null", "http://app.example.com", f"{APP}:8443"):
        assert browser.post("/orders", headers={"Origin": origin}).status_code == 403
    assert browser.post("/orders").status_code == 403


def test_asks_every_five_minutes_who_the_person_is(browser, provider, clock):
    sign_in(browser, provider)
    provider.person["family_name"] = "変更"
    clock.ahead += 290
    assert browser.get("/me").json()["last_name"] == "試験"

    clock.ahead += 10
    for _ in range(2):
        assert browser.get("/me").json()["last_name"] == "変更"
    assert provider.refreshed == 1

    provider.signed_in = False
    clock.ahead += 300
    assert browser.get("/me").status_code == 401


def test_requests_at_the_same_time_use_the_refresh_token_once(browser, provider, clock):
    sign_in(browser, provider)
    clock.ahead += 86400

    with ThreadPoolExecutor(8) as threads:
        answers = list(threads.map(lambda _: browser.get("/me").status_code, range(8)))

    assert answers == [200] * 8
    assert provider.refreshed == 1


@pytest.mark.parametrize("path", ["/oauth2/token", "/oauth2/userinfo"])
def test_goes_on_once_the_auth_app_answers_again(browser, provider, clock, path):
    sign_in(browser, provider)
    clock.ahead += 300
    provider.down = {path}
    assert browser.get("/me").status_code == 503

    provider.down = set()
    assert browser.get("/me").status_code == 200


def test_a_wrong_setting_signs_nobody_out(browser, provider, clock):
    sign_in(browser, provider)
    clock.ahead += 300
    provider.refusal = "invalid_client"
    assert browser.get("/me").status_code == 503

    provider.refusal = None
    assert browser.get("/me").status_code == 200


def test_ends_after_30_days_or_when_the_store_is_cleared(browser, provider, stored, clock):
    sign_in(browser, provider)
    clock.ahead += 30 * 86400
    assert browser.get("/me").status_code == 401

    clock.ahead = 0
    stored.update({key: "broken" for key in stored})
    assert browser.get("/me").status_code == 401
    stored.clear()
    assert browser.get("/me").status_code == 401


def test_tells_the_page_who_is_signed_in(browser, provider, clock):
    assert browser.get("/auth/me").status_code == 401

    organization = {"id": 3, "name": "課", "full_name": "部 課"}
    provider.person["organizations"] = [organization]
    sign_in(browser, provider)
    for _ in range(2):
        res = browser.get("/auth/me")
        assert res.headers["Cache-Control"] == "no-store"
        assert (res.json()["id"], res.json()["organizations"]) == (12, [organization])
        clock.ahead += 300

    provider.person["organizations"] = []
    assert browser.get("/auth/me").json()["organizations"] == []


def test_signs_out_of_the_auth_app_too(browser, provider, stored):
    sign_in(browser, provider)
    assert browser.post("/auth/sign-out", headers={"Origin": "https://other.example.com"}).status_code == 403
    assert browser.get("/me").status_code == 200

    res = browser.post("/auth/sign-out", headers={"Origin": APP})

    url = urlsplit(res.json()["next_url"])
    assert f"{url.scheme}://{url.netloc}{url.path}" == "https://auth.example.com/oauth2/logout"
    query = dict(parse_qsl(url.query))
    assert query["post_logout_redirect_uri"] == f"{APP}/"
    assert jwt.decode(query["id_token_hint"], options={"verify_signature": False})["sub"] == "12"
    assert stored == {} and list(browser.cookies) == []

    again = browser.post("/auth/sign-out", headers={"Origin": APP})
    assert (again.status_code, again.json()) == (200, {"next_url": f"{APP}/"})
