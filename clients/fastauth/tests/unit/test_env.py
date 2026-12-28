import importlib

import pytest

import fastauth.decode
import fastauth.env


@pytest.fixture
def reload_env(monkeypatch):
    def reload(**env):
        for key, value in env.items():
            if value is None:
                monkeypatch.delenv(key, raising=False)
            else:
                monkeypatch.setenv(key, value)
        return importlib.reload(fastauth.env)

    yield reload
    monkeypatch.undo()
    importlib.reload(fastauth.env)


def test_host_without_scheme_accepts_http_and_https(reload_env):
    env = reload_env(HOST_RESOURCE_APP="app.example.com")

    assert env.JWT_AUDIENCE == ["app.example.com", "http://app.example.com", "https://app.example.com"]


def test_host_with_scheme_accepts_it_with_and_without_the_scheme(reload_env):
    env = reload_env(HOST_RESOURCE_APP="https://app.example.com")

    assert env.JWT_AUDIENCE == ["https://app.example.com", "app.example.com"]


def test_auth_app_is_taken_from_jwks_endpoint(reload_env):
    env = reload_env(JWKS_ENDPOINT="https://auth.example.com:8443/api/tokens/jwks")

    assert env.AUTH_APP_PROTOCOL == "https"
    assert env.AUTH_APP_HOST == "auth.example.com:8443"


NOT_REGISTERED = dict.fromkeys(
    ("AUTH_ISSUER_URL", "AUTH_APP_ID", "AUTH_KEY_STORE", "AUTH_SYSTEM_USER_ID", "AUTH_API_IDENTIFIER")
    + ("AUTH_CLIENT_SECRET", "AUTH_APP_URL", "AUTH_SESSION_STORE")
)


def test_missing_jwks_endpoint_fails_on_import(reload_env):
    with pytest.raises(Exception, match="JWKS_ENDPOINT"):
        reload_env(JWKS_ENDPOINT=None)


def test_an_app_that_only_verifies_tokens_needs_its_host(reload_env):
    with pytest.raises(Exception, match="HOST_RESOURCE_APP"):
        reload_env(HOST_RESOURCE_APP=None, **NOT_REGISTERED)


def test_a_registered_app_without_a_host_accepts_no_token(reload_env, monkeypatch):
    env = reload_env(HOST_RESOURCE_APP=None)
    assert env.JWT_AUDIENCE == []

    monkeypatch.setattr(fastauth.decode, "JWT_AUDIENCE", env.JWT_AUDIENCE)
    for decode in (fastauth.decode.decode_access_token_using_jwks, fastauth.decode.decode_access_token_using_jwks_v2):
        with pytest.raises(Exception, match="HOST_RESOURCE_APP"):
            decode("token")


def test_the_app_registration_is_optional(reload_env):
    env = reload_env(**NOT_REGISTERED)

    assert (env.AUTH_ISSUER_URL, env.AUTH_APP_ID) == (None, None)


@pytest.mark.parametrize("missing", ["AUTH_ISSUER_URL", "AUTH_APP_ID", "AUTH_KEY_STORE"])
def test_a_part_of_the_app_registration_fails_on_import(reload_env, missing):
    with pytest.raises(Exception, match=missing):
        reload_env(**{missing: None})


def test_a_system_user_needs_the_app(reload_env):
    with pytest.raises(Exception, match="AUTH_SYSTEM_USER_ID"):
        reload_env(**{**NOT_REGISTERED, "AUTH_SYSTEM_USER_ID": "sysuser-a1b2c3d4"})


def test_an_app_that_only_serves_an_api_needs_no_approval(reload_env):
    api = {"AUTH_API_IDENTIFIER": "https://auth.example.com/apis/api-a1b2c3d4"}
    reload_env(HOST_RESOURCE_APP=None, **{**NOT_REGISTERED, "AUTH_ISSUER_URL": "https://auth.example.com", **api})

    with pytest.raises(Exception, match="AUTH_ISSUER_URL"):
        reload_env(**{**NOT_REGISTERED, **api})


SIGN_IN = {
    "AUTH_ISSUER_URL": "https://auth.example.com",
    "AUTH_APP_ID": "app-a1b2c3d4",
    "AUTH_CLIENT_SECRET": "auth_cs_secret",
    "AUTH_APP_URL": "https://app.example.com",
    "AUTH_SESSION_STORE": "sessions:store",
}


def test_an_app_that_only_signs_people_in_needs_no_key(reload_env):
    reload_env(HOST_RESOURCE_APP=None, **{**NOT_REGISTERED, **SIGN_IN})


@pytest.mark.parametrize("missing", SIGN_IN)
def test_a_part_of_the_sign_in_settings_fails_on_import(reload_env, missing):
    with pytest.raises(Exception, match=missing):
        reload_env(**{**NOT_REGISTERED, **SIGN_IN, missing: None})


@pytest.mark.parametrize("url", ["app.example.com", "https://app.example.com/", "https://app.example.com?a=b", "ftp://app"])
def test_the_url_of_the_app_is_a_url(reload_env, url):
    with pytest.raises(Exception, match="AUTH_APP_URL"):
        reload_env(AUTH_APP_URL=url)
