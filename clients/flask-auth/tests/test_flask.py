import pytest
import requests
from flask import Blueprint, Flask
from teppen_flask_auth import (
    ApiAuth,
    KeyStore,
    Person,
    SessionStore,
    add_auth_setup,
    add_sign_in,
    authorize,
    require_sign_in,
)
from teppen_flask_auth.authorization import _access_tokens

SETTINGS = {
    "AUTH_ISSUER_URL": "https://auth.example.com",
    "AUTH_APP_ID": "app-a1b2c3d4",
    "AUTH_CLIENT_SECRET": "auth_cs_secret",
    "AUTH_APP_URL": "https://app.example.com",
}
NOBODY = SessionStore(
    read=lambda key: None, add=lambda *_: None, replace=lambda *_: False, delete=lambda key: None
)


# What a sign-in does is tested in clients/auth-core and, through Flask and Dash, in clients/contract.
@pytest.fixture(autouse=True)
def settings(monkeypatch):
    for name, value in SETTINGS.items():
        monkeypatch.setenv(name, value)
    monkeypatch.setenv("AUTH_API_IDENTIFIER", "https://auth.example.com/apis/api-a1b2c3d4")
    _access_tokens.cache_clear()


def test_asks_to_sign_in_only_where_the_app_says():
    app = Flask(__name__)
    add_sign_in(app, NOBODY)
    inside = Blueprint("inside", __name__)
    inside.before_request(require_sign_in)
    inside.add_url_rule("/orders", view_func=lambda: "orders")
    app.register_blueprint(inside)
    app.add_url_rule("/me", "me", view_func=authorize(Person)(lambda who: str(who.id)))
    app.add_url_rule("/health", "health", view_func=lambda: "ok")

    browser = app.test_client()
    assert [browser.get(path).status_code for path in ("/orders", "/me", "/health")] == [401, 401, 200]


@pytest.mark.parametrize("missing", SETTINGS)
def test_names_the_setting_that_is_missing(monkeypatch, missing):
    monkeypatch.delenv(missing)

    with pytest.raises(Exception, match=missing):
        add_sign_in(Flask(__name__), NOBODY)


def test_an_api_needs_its_settings_from_the_start(monkeypatch):
    monkeypatch.delenv("AUTH_API_IDENTIFIER")

    with pytest.raises(Exception, match="AUTH_API_IDENTIFIER"):
        authorize(Person, scopes=["orders:read"])


@pytest.mark.parametrize("missing", ["AUTH_ISSUER_URL", "AUTH_APP_ID"])
def test_the_approval_names_the_setting_that_is_missing(monkeypatch, missing):
    monkeypatch.delenv(missing)

    with pytest.raises(Exception, match=missing):
        add_auth_setup(Flask(__name__), KeyStore(read=lambda: None, write=lambda text: None))


# How it calls is tested in clients/fastauth/tests/unit and, through Flask and Dash, in clients/contract.
def test_calls_as_a_system_user_only_once_it_is_set_up(monkeypatch):
    def call():
        auth = ApiAuth("https://auth.example.com/apis/api-stock")
        requests.get("https://stock.example.com/items", auth=auth, timeout=10)

    monkeypatch.delenv("AUTH_SYSTEM_USER_ID", raising=False)
    with Flask(__name__).app_context():
        with pytest.raises(Exception, match="AUTH_SYSTEM_USER_ID"):
            call()
        monkeypatch.setenv("AUTH_SYSTEM_USER_ID", "sysuser-a1b2c3d4")
        with pytest.raises(Exception, match="add_auth_setup"):
            call()
