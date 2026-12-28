import json
import time
from types import SimpleNamespace

import jwt
import pytest
import requests
from cryptography.hazmat.primitives.asymmetric import rsa

import teppen_auth_core.issuer_keys
from teppen_auth_core import AccessTokens, IssuerKeys, RequestRefused

KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
OTHER_KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
JWKS_URL = "https://auth.example.com/.well-known/jwks.json"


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
        return SimpleNamespace(status_code=200, json=lambda: {"keys": issuer.keys})

    monkeypatch.setattr(teppen_auth_core.issuer_keys.requests, "get", get)
    monkeypatch.setattr(teppen_auth_core.issuer_keys, "time", SimpleNamespace(monotonic=lambda: clock.now))
    return issuer


@pytest.fixture
def tokens(issuer):
    issuer_url = "https://auth.example.com"
    return AccessTokens(issuer_url, f"{issuer_url}/apis/api-a1b2c3d4", IssuerKeys.of(issuer_url))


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


def refusal(tokens, token, *scopes):
    """The status and WWW-Authenticate; None if the token is let in."""
    try:
        tokens.caller(token, scopes or ("orders:read",))
        return None
    except RequestRefused as e:
        return e.status, dict(e.headers).get("WWW-Authenticate")


INVALID = (401, 'Bearer error="invalid_token"')


def test_tells_who_calls(tokens):
    caller = tokens.caller(token(), ["orders:read"])
    assert vars(caller) == {
        "client_id": "app-caller00",
        "user_id": None,
        "system_user_id": "sysuser-a1b2c3d4",
        "scopes": {"items:read", "orders:read"},
        "jti": "jti-1",
    }

    for_a_person = tokens.caller(token(sub="12"), ["orders:read"])
    assert (for_a_person.user_id, for_a_person.system_user_id) == (12, None)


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
def test_refuses_what_is_not_a_token_for_this_api(tokens, refused):
    assert refusal(tokens, refused()) == INVALID


def test_asks_for_a_token(tokens):
    assert refusal(tokens, None) == (401, "Bearer")


@pytest.mark.parametrize("scope", ["orders:read", "orders:write", "orders:read orders:writer", None])
def test_needs_all_the_scopes(tokens, scope):
    both = ("orders:read", "orders:write")
    assert refusal(tokens, token(scope=scope), *both) == (
        403,
        'Bearer error="insufficient_scope", scope="orders:read orders:write"',
    )
    assert refusal(tokens, token(scope="orders:write orders:read"), *both) is None


def test_an_operation_without_scopes_is_closed(tokens):
    with pytest.raises(Exception, match="スコープ"):
        tokens.caller(token(), [])


def test_follows_the_keys_without_asking_for_each_token(tokens, issuer):
    for _ in range(3):
        assert refusal(tokens, token()) is None
        assert refusal(tokens, token(header={"kid": "made-up"})) == INVALID
    assert issuer.asked == 1

    issuer.keys = [jwk(KEY, "k1"), jwk(OTHER_KEY, "k2")]
    issuer.clock.now += 60
    assert refusal(tokens, token(key=OTHER_KEY, header={"kid": "k2"})) is None
    assert issuer.asked == 2

    issuer.keys = [jwk(OTHER_KEY, "k2")]
    issuer.clock.now += 3600
    assert refusal(tokens, token()) == INVALID  # the auth app withdrew the key


def test_does_not_let_in_without_the_keys(tokens, issuer):
    issuer.down = True
    for _ in range(2):
        assert refusal(tokens, token()) == (503, None)
    assert issuer.asked == 1

    issuer.down = False
    issuer.clock.now += 5
    assert refusal(tokens, token()) is None

    issuer.down = True
    issuer.clock.now += 60
    assert refusal(tokens, token(header={"kid": "k2"})) == INVALID
    assert refusal(tokens, token()) is None  # the keys still hold
    issuer.clock.now += 3600
    assert refusal(tokens, token()) == (503, None)
