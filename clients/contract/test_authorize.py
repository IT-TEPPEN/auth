"""One API lets in whom it names: people, whether they come themselves or another app calls for them, and
system users. An app that is called for a person goes on to the API of another app, as that person."""

import base64
import hashlib
import json
import secrets
from urllib.parse import parse_qs, urlencode, urlsplit

import jwt
import pytest
import requests
from conftest import CALLS_AS_SYSTEM_USER, HAS_AUTHORIZE, Browser, ok

pytestmark = pytest.mark.skipif(not HAS_AUTHORIZE, reason="this library has no authorize yet (C2-2 of docs/roadmap.md)")


def claims(token):
    return jwt.decode(token, options={"verify_signature": False})


def call(sample, token, url=None):
    return requests.get(f"{url or sample.url}/api/stock-token", headers={"Authorization": f"Bearer {token}"})


class CallingApp:
    """The app the person signed in to, which calls sample for them."""

    URL = "http://127.0.0.1:9"  # nobody opens it

    def __init__(self, sample, issuer_url, admin):
        self.issuer_url, self.session, self.sample = issuer_url, admin.session, sample
        v3 = f"{issuer_url}/api/v3"
        self.app_id = ok(self.session.post(f"{v3}/apps", json={"name": "勤怠"}))["id"]
        app = f"{v3}/apps/{self.app_id}"
        sso = {"client_type": "confidential", "redirect_uris": [f"{self.URL}/callback"]}
        ok(self.session.post(f"{app}/sso", json=sso))
        secret = {"name": "contract", "expires_in_days": 1}
        self.secret = ok(self.session.post(f"{app}/sso/client-secrets", json=secret))["value"]
        grant = {"api_id": sample.api_id, "scope": "orders:read", "mode": "delegated"}
        ok(self.session.post(f"{app}/grants", json=grant))

    def token_for(self, browser: Browser) -> str:
        """The token to call sample with for the person of browser."""
        verifier = secrets.token_urlsafe(48)
        query = {
            "response_type": "code",
            "client_id": self.app_id,
            "redirect_uri": f"{self.URL}/callback",
            "scope": "openid orders:read",
            "resource": self.sample.api_identifier,
            "state": "state",
            "nonce": "nonce",
            "code_challenge": base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).rstrip(b"=").decode(),
            "code_challenge_method": "S256",
        }
        back = browser.visit_the_auth_app(f"{self.issuer_url}/oauth2/authorize?{urlencode(query)}")
        code = parse_qs(urlsplit(back).query)["code"][0]
        signed_in = self._ask(
            grant_type="authorization_code", code=code, redirect_uri=query["redirect_uri"], code_verifier=verifier
        )
        return self._ask(
            grant_type="urn:ietf:params:oauth:grant-type:token-exchange",
            subject_token=signed_in["access_token"],
            subject_token_type="urn:ietf:params:oauth:token-type:access_token",
            resource=self.sample.api_identifier,
        )["access_token"]

    def _ask(self, **form: str) -> dict:
        return ok(requests.post(f"{self.issuer_url}/oauth2/token", data=form, auth=(self.app_id, self.secret)))


def approve(sample, gate, admin):
    """The administrator approves the key the sample shows."""
    (key,) = ok(requests.get(f"{sample.url}/auth-setup/jwks.json"))["keys"]
    assert set(key) == {"kty", "crv", "x", "y"}
    requests_of_app = f"{gate.url}/api/v3/apps/{sample.app_id}/approval-requests"
    request = {"repository_url": "https://git.example.com/sample", "public_key": json.dumps(key)}
    requested = ok(admin.session.post(requests_of_app, json=request))["approval_request"]["id"]
    ok(admin.session.post(f"{requests_of_app}/{requested}/approve"))


@pytest.fixture(scope="session")
def _relay(run_sample, _open_gate, admin):
    with run_sample() as sample:
        approve(sample, _open_gate[0], admin)
        yield sample, CallingApp(sample, _open_gate[0].url, admin)


@pytest.fixture
def relay(_relay, gate):
    return _relay[0]


@pytest.fixture
def calling_app(_relay):
    return _relay[1]


@pytest.fixture
def token(relay, calling_app, gate, user):
    return calling_app.token_for(Browser(relay, gate, user))


def test_goes_on_as_the_person(relay, calling_app, token, stock_api, user):
    given = claims(ok(call(relay, token))["token"])

    assert (given["aud"], given["sub"], given["client_id"]) == (stock_api["identifier"], str(user.id), relay.app_id)
    assert given["act"] == {"sub": relay.app_id, "act": {"sub": calling_app.app_id}}
    assert given["scope"] == "items:read"


def test_uses_a_token_again_for_the_same_caller_only(relay, calling_app, token, gate, api, admin, stock_api):
    asked = len(gate.exchanged)
    first = ok(call(relay, token))["token"]
    assert ok(call(relay, token))["token"] == first
    assert gate.exchanged[asked:] == [stock_api["identifier"]]

    other = api.new_user(admin)
    second = ok(call(relay, calling_app.token_for(Browser(relay, gate, other))))["token"]
    assert claims(second)["sub"] == str(other.id)


def test_every_process_uses_the_approved_key(relay, token):
    assert ok(call(relay, token, relay.other_url))["token"]


def test_one_api_serves_the_person_and_the_apps_that_call_for_them(relay, calling_app, token, gate, user):
    browser = Browser(relay, gate, user)
    assert browser.get("/api/orders").status_code == 401
    browser.sign_in()

    themselves = browser.get("/api/orders").json()
    through_an_app = requests.get(f"{relay.url}/api/orders", headers={"Authorization": f"Bearer {token}"}).json()

    assert (themselves["user_id"], themselves["client_id"]) == (user.id, None)
    assert (through_an_app["user_id"], through_an_app["client_id"]) == (user.id, calling_app.app_id)
    given = claims(ok(browser.get("/api/stock-token"))["token"])
    assert (given["sub"], given["client_id"], given.get("act")) == (str(user.id), relay.app_id, None)


def test_a_wrong_token_is_refused_even_of_who_is_signed_in(relay, gate, user):
    browser = Browser(relay, gate, user)
    browser.sign_in()

    res = browser.get("/api/orders", headers={"Authorization": "Bearer x", "Accept": "text/html"})

    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, 'Bearer error="invalid_token"')


@pytest.fixture
def sign(relay, gate):
    """The token of another app for relay, as the auth app would sign it."""

    def sign(sub, scope="orders:read"):
        given = {"iss": gate.url, "aud": relay.api_identifier, "client_id": "app-caller00", "iat": 1, "jti": "j"}
        headers = {"typ": "at+jwt", "kid": gate.KEY_ID}
        claims = {**given, "exp": 4_000_000_000, "sub": sub, "scope": scope}
        return jwt.encode(claims, gate.key, algorithm="RS256", headers=headers)

    return sign


def test_lets_in_only_whom_the_api_names(relay, gate, user, sign):
    def status(path, token):
        return requests.get(f"{relay.url}{path}", headers={"Authorization": f"Bearer {token}"}).status_code

    person, system_user = sign("1"), sign("sysuser-a1b2c3d4")
    asked = len(gate.exchanged)
    assert [status("/api/orders", token) for token in (person, system_user)] == [200, 200]
    assert [status("/api/batch", token) for token in (person, system_user)] == [403, 200]
    assert status("/api/stock-token", system_user) == 403
    assert status("/api/stock-token", sign("1", "other:read")) == 403
    assert [status("/orders", token) for token in (person, system_user)] == [401, 401]  # no app named there
    assert len(gate.exchanged) == asked

    browser = Browser(relay, gate, user)
    browser.sign_in()
    res = browser.get("/api/batch", headers={"Accept": "text/html"})
    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, "Bearer")


@pytest.mark.skipif(not CALLS_AS_SYSTEM_USER, reason="this library cannot yet (C2-2 of docs/roadmap.md)")
def test_calls_another_app_as_its_own_system_user(relay, stock_api, stock_app, sign, gate, admin):
    v3, scope = f"{gate.url}/api/v3", {"api_id": stock_api["id"], "scope": "items:read"}
    ok(admin.session.post(f"{v3}/apps/{relay.app_id}/grants", json={**scope, "mode": "system_user"}))
    system_user = ok(admin.session.post(f"{v3}/system-users", json={"app_id": relay.app_id, "name": "batch"}))
    given = {"version": system_user["version"], "scopes": [scope]}
    ok(admin.session.patch(f"{v3}/system-users/{system_user['id']}", json=given))

    def call():
        headers = {"Authorization": f"Bearer {sign('sysuser-a1b2c3d4')}"}
        return ok(requests.get(f"{relay.url}/api/batch-items", params={"system_user_id": system_user["id"]}, headers=headers))

    stock_app.refuses = 1
    assert [call(), call()] == [{"items": 3}] * 2

    refused, *renewed = stock_app.tokens
    assert renewed[0] == renewed[1] != refused  # used again, but not once it is refused
    given = claims(renewed[0])
    assert (given["aud"], given["sub"]) == (stock_api["identifier"], system_user["id"])
    assert (given["client_id"], given["scope"]) == (relay.app_id, "items:read")


def test_stops_once_the_person_signed_out(relay, token, gate, user):
    assert user.session.delete(f"{gate.url}/api/auth/sign-in").ok

    res = call(relay, token)

    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, 'Bearer error="invalid_token"')


def test_goes_on_once_the_auth_app_answers_again(relay, token, gate):
    assert requests.get(f"{relay.url}/api/orders", headers={"Authorization": f"Bearer {token}"}).ok
    gate.shut_path = "/oauth2/token"
    assert call(relay, token).status_code == 503
    gate.shut_path = ""
    assert call(relay, token).status_code == 200


def test_needs_the_approval_and_the_grant(run_sample, gate, admin, user):
    with run_sample(may_read_stock=False) as sample:
        token = CallingApp(sample, gate.url, admin).token_for(Browser(sample, gate, user))
        assert call(sample, token).status_code == 503

        approve(sample, gate, admin)

        assert call(sample, token).status_code == 403


def test_goes_on_with_a_new_key_once_it_is_approved(run_sample, gate, admin, user):
    with run_sample() as sample:
        approve(sample, gate, admin)
        browser, calling_app = Browser(sample, gate, user), CallingApp(sample, gate.url, admin)
        for url in (sample.url, sample.other_url):
            assert call(sample, calling_app.token_for(browser), url).status_code == 200

        approve(sample, gate, admin)

        for url in (sample.url, sample.other_url):
            assert call(sample, calling_app.token_for(browser), url).status_code == 200


def test_tells_whether_the_app_is_approved(run_sample, gate, admin):
    with run_sample() as sample:
        page = requests.get(f"{sample.url}/auth-setup", headers={"Accept": "text/html"}, allow_redirects=False)
        assert page.status_code == 200 and "承認前" in page.text

        approve(sample, gate, admin)

        for url in (sample.url, sample.other_url):
            assert "承認済み" in requests.get(f"{url}/auth-setup").text
