import json
import time
from functools import partial

import jwt
import pytest
import requests
from conftest import HAS_AUTHORIZE, ok
from cryptography.hazmat.primitives.asymmetric import ec, rsa
from jwt.algorithms import ECAlgorithm

INVALID = 'Bearer error="invalid_token"'


def call(sample, token, method="GET"):
    return requests.request(method, f"{sample.url}/api/orders", headers={"Authorization": f"Bearer {token}"})


@pytest.fixture(scope="session")
def calling_app(_open_gate, admin):
    """An approved app: its ID, and issue(system_user_id, api_identifier) for its tokens."""
    issuer_url = _open_gate[0].url
    key = ec.generate_private_key(ec.SECP256R1())
    app_id = ok(admin.session.post(f"{issuer_url}/api/v3/apps", json={"name": "呼ぶアプリ"}))["id"]
    app = f"{issuer_url}/api/v3/apps/{app_id}"
    exported = json.loads(ECAlgorithm.to_jwk(key.public_key()))
    jwk = {name: exported[name] for name in ("kty", "crv", "x", "y")}
    request = {"repository_url": "https://git.example.com/app", "public_key": json.dumps(jwk)}
    requested = ok(admin.session.post(f"{app}/approval-requests", json=request))["approval_request"]["id"]
    ok(admin.session.post(f"{app}/approval-requests/{requested}/approve"))

    def issue(system_user_id, api_identifier):
        now = int(time.time())
        claims = {"iss": app_id, "sub": system_user_id, "aud": issuer_url, "iat": now, "exp": now + 60}
        form = {
            "grant_type": "urn:ietf:params:oauth:grant-type:jwt-bearer",
            "assertion": jwt.encode(claims, key, algorithm="ES256"),
            "resource": api_identifier,
        }
        return ok(requests.post(f"{issuer_url}/oauth2/token", data=form))["access_token"]

    return app_id, issue


def test_tells_which_system_user_calls(sample, gate, admin, calling_app):
    app_id, issue = calling_app
    v3 = f"{gate.url}/api/v3"
    scope = {"api_id": sample.api_id, "scope": "orders:read"}
    ok(admin.session.post(f"{v3}/apps/{app_id}/grants", json={**scope, "mode": "system_user"}))
    caller = ok(admin.session.post(f"{v3}/system-users", json={"app_id": app_id, "name": "batch"}))
    change = {"version": caller["version"], "scopes": [scope]}
    ok(admin.session.patch(f"{v3}/system-users/{caller['id']}", json=change))

    token = issue(caller["id"], sample.api_identifier)

    res = call(sample, token)
    assert res.status_code == 200, res.text
    assert res.json() == {
        "client_id": app_id,
        "user_id": None,
        "system_user_id": caller["id"],
        "scopes": ["orders:read"],
        "jti": jwt.decode(token, options={"verify_signature": False})["jti"],
    }
    assert call(sample, token, "POST").status_code == 403


def sign(sample, gate, key=None, algorithm="RS256", header=None, **changes):
    """A token as the auth app would issue it, but for the changes."""
    now = int(time.time())
    claims = {
        "iss": gate.url,
        "sub": "sysuser-a1b2c3d4",
        "client_id": "app-caller00",
        "aud": sample.api_identifier,
        "scope": "orders:read other:read",
        "iat": now,
        "exp": now + 600,
        "jti": "jti-1",
        **changes,
    }
    if key is None and algorithm == "RS256":
        key = gate.key
    headers = {"typ": "at+jwt", "kid": gate.KEY_ID, **(header or {})}
    return jwt.encode({k: v for k, v in claims.items() if v is not None}, key, algorithm=algorithm, headers=headers)


@pytest.fixture
def token(sample, gate):
    return partial(sign, sample, gate)


def test_tells_for_whom_an_app_calls(sample, token):
    caller = call(sample, token(sub="12")).json()

    assert (caller["user_id"], caller["system_user_id"], caller["client_id"]) == (12, None, "app-caller00")
    assert sorted(caller["scopes"]) == ["orders:read", "other:read"]


@pytest.mark.parametrize(
    "wrong",
    [
        pytest.param({"key": rsa.generate_private_key(public_exponent=65537, key_size=2048)}, id="signed by another"),
        pytest.param({"header": {"kid": "made-up"}}, id="unknown key"),
        pytest.param({"header": {"typ": "JWT"}}, id="an ID token"),
        pytest.param({"key": "x" * 32, "algorithm": "HS256"}, id="another algorithm"),
        pytest.param({"algorithm": "none"}, id="no signature"),
        pytest.param({"exp": 1}, id="expired"),
        pytest.param({"iss": "https://other.example.com"}, id="another issuer"),
        pytest.param({"aud": "https://other.example.com/apis/api-other000"}, id="another API"),
        pytest.param({"sub": "app-caller00"}, id="sub of neither kind"),
        pytest.param({"sub": "0"}, id="no user"),
        pytest.param({"scope": ["orders:read"]}, id="scope not a string"),
        *(
            pytest.param({claim: None}, id=f"without {claim}")
            for claim in ("iss", "sub", "aud", "exp", "iat", "jti", "client_id")
        ),
    ],
)
def test_refuses_what_is_not_a_token_for_this_api(sample, token, wrong):
    res = call(sample, token(**wrong))

    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, INVALID)


def test_refuses_what_is_not_a_token(sample):
    res = call(sample, "x")

    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, INVALID)


@pytest.mark.skipif(HAS_AUTHORIZE, reason="its sample lets people in there too: test_authorize.py")
def test_a_person_signed_in_to_the_app_needs_a_token_too(browser):
    browser.sign_in()

    res = browser.get("/api/orders", headers={"Accept": "text/html"})

    assert (res.status_code, res.headers["WWW-Authenticate"]) == (401, "Bearer")


def test_a_token_does_not_sign_in(sample, token):
    res = requests.get(f"{sample.url}/orders", headers={"Authorization": f"Bearer {token(sub='12')}"})

    assert res.status_code == 401


@pytest.mark.parametrize("scope", ["orders:read", "orders:write", "orders:read orders:writer", None])
def test_needs_all_the_scopes(sample, token, scope):
    res = call(sample, token(scope=scope), "POST")

    assert res.status_code == 403
    assert res.headers["WWW-Authenticate"] == 'Bearer error="insufficient_scope", scope="orders:read orders:write"'
    assert call(sample, token(scope="orders:write orders:read"), "POST").status_code == 200


def test_does_not_ask_for_the_keys_for_each_token(sample, gate, token):
    for kid in ("made-up-1", "made-up-2", "made-up-3"):
        assert call(sample, token(header={"kid": kid})).status_code == 401
        assert call(sample, token()).status_code == 200
    assert gate.times_asked_for_keys <= 1


def test_lets_nobody_in_without_the_keys(run_sample, gate):
    with run_sample() as sample:  # one that has asked for no keys yet
        token = sign(sample, gate)

        gate.shut = True
        assert call(sample, token).status_code == 503

        gate.shut = False
        time.sleep(5)  # it waits this long before it asks again
        assert call(sample, token).status_code == 200
