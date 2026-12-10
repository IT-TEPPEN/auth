import pytest

import fastauth.request
from fastauth import get_organization, get_user, get_users
from fastauth.exceptions import AuthenticationServerException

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


class Response:
    def __init__(self, status_code, body=None):
        self.status_code = status_code
        self._body = body

    def json(self):
        return self._body


@pytest.fixture
def get(monkeypatch):
    calls = []
    responses = []

    def fake_get(url):
        calls.append(url)
        return responses.pop(0)

    monkeypatch.setattr(fastauth.request.requests, "get", fake_get)
    return calls, responses


def test_get_user(get):
    calls, responses = get
    responses.append(Response(200, USER))

    user = get_user(12)

    assert calls == ["http://auth.example.com/api/users/12"]
    assert user.email == "taro@example.com"
    assert user.organization_id is None


def test_get_user_not_found_is_none(get):
    get[1].append(Response(404, {"detail": "not found"}))

    assert get_user(99) is None


def test_get_user_server_error_raises(get):
    get[1].append(Response(500))

    with pytest.raises(AuthenticationServerException):
        get_user(12)


def test_get_users_builds_the_query(get):
    calls, responses = get
    responses.append(Response(200, [USER]))

    users = get_users(user_ids=[12, 13], email="taro@example.com", only_before_assign=True)

    assert calls == [
        "http://auth.example.com/api/users"
        "?user_id=12&user_id=13&email=taro@example.com&only_before_assign=True"
    ]
    assert [u.id for u in users] == [12]


def test_get_organization(get):
    calls, responses = get
    member = {k: USER[k] for k in ("id", "employee_num", "last_name", "first_name", "phs_number")}
    responses.append(Response(200, {"id": 3, "name": "課", "parent": 1, "users": [member]}))

    org = get_organization(3)

    assert calls == ["http://auth.example.com/api/organizations/3"]
    assert org.users[0].id == 12
