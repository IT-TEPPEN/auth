from types import SimpleNamespace

import pytest

import fastauth.registered_app
import fastauth.request
import fastauth.system_user_token
from conftest import response
from fastauth import get_organization, get_organizations, get_user, get_users
from fastauth.exceptions import (
    AppNotApprovedException,
    AuthenticationServerException,
    RefusedByAuthAppException,
)

USER = {
    "id": 12,
    "email": "taro@example.com",
    "employee_num": "00000000012",
    "name": "試験 太郎",
    "last_name": "試験",
    "first_name": "太郎",
    "phs_number": "1234",
    "is_admin": False,
}


@pytest.fixture
def api(monkeypatch):
    """The auth app's API: gives the answers in order, and keeps what it was asked."""
    api = SimpleNamespace(answers=[], calls=[])

    def get(url, params, headers, timeout):
        api.calls.append((url, params, headers))
        return api.answers.pop(0)

    monkeypatch.setattr(fastauth.request.requests, "get", get)
    return api


@pytest.fixture
def without_registration(monkeypatch):
    monkeypatch.setattr(fastauth.request, "AUTH_APP_ID", None)


@pytest.fixture
def approve(app_keys_module, auth_app):
    """Has the app's next key approved; the app does not know yet."""

    def approve():
        keys = fastauth.registered_app.registered_app().keys
        keys.make_next()
        auth_app.statuses.clear()
        auth_app.set(keys.next().public_jwk(), "approved")

    return approve


def tokens_sent(api):
    return [headers["Authorization"] for _, _, headers in api.calls]


def test_an_app_that_is_not_registered_calls_without_a_token(without_registration, api):
    api.answers += [response(200, USER)]

    user = get_user(12)

    assert api.calls == [("http://auth.example.com/api/users/12", None, {})]
    assert user.email == "taro@example.com"
    assert user.organization_id is None


def test_get_users_builds_the_query(without_registration, api):
    api.answers += [response(200, [{**USER, "phs_number": None}])]

    users = get_users(user_ids=[12, 13], email="taro+1@example.com", only_before_assign=True)

    assert api.calls == [
        (
            "http://auth.example.com/api/users",
            {"user_id": [12, 13], "email": "taro+1@example.com", "only_before_assign": "True"},
            {},
        )
    ]
    assert [u.phs_number for u in users] == [None]


def test_get_organization(without_registration, api):
    member = {k: USER[k] for k in ("id", "employee_num", "last_name", "first_name", "phs_number")}
    api.answers += [response(200, {"id": 3, "name": "課", "parent": 1, "users": [member]})]

    org = get_organization(3)

    assert api.calls[0][0] == "http://auth.example.com/api/organizations/3"
    assert org.users[0].id == 12


def test_none_is_only_for_what_is_not_there(without_registration, api):
    api.answers += [response(404, {"detail": "not found"})] * 2
    assert get_user(99) is None
    assert get_organization(99) is None

    for status in (401, 403, 500):
        for call in (lambda: get_user(12), get_users, lambda: get_organization(3), get_organizations):
            api.answers += [response(status, {"detail": "refused"})]
            with pytest.raises(AuthenticationServerException, match=str(status)):
                call()


def test_the_token_is_used_until_just_before_it_expires(approve, api, auth_app, monkeypatch):
    clock = SimpleNamespace(now=1000.0)
    monkeypatch.setattr(fastauth.system_user_token, "time", SimpleNamespace(monotonic=lambda: clock.now))
    approve()
    api.answers += [response(200, USER)] * 4

    get_user(12)
    clock.now += 3600 - 61
    get_user(12)
    clock.now += 1
    get_user(12)

    assert tokens_sent(api) == ["Bearer token-1", "Bearer token-1", "Bearer token-2"]


def test_a_refused_token_is_renewed_once(approve, api):
    approve()
    api.answers += [response(401, {}), response(200, USER), response(401, {}), response(401, {})]

    assert get_user(12).id == 12
    with pytest.raises(AuthenticationServerException, match="401"):
        get_user(12)

    assert tokens_sent(api) == [f"Bearer token-{n}" for n in (1, 2, 2, 3)]


def test_goes_on_with_the_key_that_replaced_the_one_before(approve, api):
    approve()
    api.answers += [response(200, USER), response(401, {}), response(200, USER)]
    get_user(12)

    approve()

    assert get_user(12).id == 12


def test_never_calls_without_a_token_instead(app_keys_module, approve, api, auth_app, monkeypatch):
    with pytest.raises(AppNotApprovedException, match="https://auth.example.com/apps/app-a1b2c3d4"):
        get_user(12)

    approve()
    auth_app.refusal = {"error": "invalid_scope", "error_description": "not assigned"}
    with pytest.raises(RefusedByAuthAppException, match="invalid_scope"):
        get_user(12)

    auth_app.refusal, auth_app.down = None, True
    with pytest.raises(AuthenticationServerException):
        get_user(12)

    monkeypatch.setattr(fastauth.request, "AUTH_SYSTEM_USER_ID", None)
    fastauth.request._token.cache_clear()
    with pytest.raises(Exception, match="AUTH_SYSTEM_USER_ID"):
        get_user(12)
    assert api.calls == []


def test_says_why_a_system_user_gets_no_token(approve, api, auth_app, monkeypatch):
    approve()
    monkeypatch.setattr(
        auth_app, "_token", lambda data: {"error": "invalid_grant", "error_description": "sub must be active"}
    )
    for _ in range(2):  # with the key as the next one, and then as the approved one
        with pytest.raises(RefusedByAuthAppException, match="sub must be active"):
            get_user(12)
