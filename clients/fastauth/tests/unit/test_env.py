import importlib

import pytest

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


@pytest.mark.parametrize("missing", ["JWKS_ENDPOINT", "HOST_RESOURCE_APP"])
def test_missing_setting_fails_on_import(reload_env, missing):
    with pytest.raises(Exception, match=missing):
        reload_env(**{missing: None})


def test_the_app_registration_is_optional(reload_env):
    env = reload_env(AUTH_ISSUER_URL=None, AUTH_APP_ID=None)

    assert (env.AUTH_ISSUER_URL, env.AUTH_APP_ID) == (None, None)


@pytest.mark.parametrize("missing", ["AUTH_ISSUER_URL", "AUTH_APP_ID"])
def test_half_of_the_app_registration_fails_on_import(reload_env, missing):
    with pytest.raises(Exception, match=missing):
        reload_env(**{missing: None})
