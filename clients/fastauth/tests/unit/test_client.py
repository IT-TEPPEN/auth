import time

import jwt
import pytest
import requests

import fastauth.client
from fastauth import AuthClientV2
from fastauth.exceptions import AuthenticationServerException

TOKEN_ENDPOINT = "http://auth.example.com/api/v2/tokens"


def token(name, expires_in=600):
    # AuthClientV2 reads only exp, without checking the signature
    return jwt.encode({"sub": name, "exp": int(time.time()) + expires_in}, "s" * 32, algorithm="HS256")


class Response:
    def __init__(self, status_code, body=None):
        self.status_code = status_code
        self._body = body or {}
        self.text = str(body)

    def json(self):
        return self._body


class FakeServer:
    """Records the calls AuthClientV2 makes through requests and answers them in order."""

    def __init__(self):
        self.token_calls = []
        self.token_responses = []
        self.api_calls = []
        self.api_responses = []

    def post(self, url, json=None, headers=None):
        self.token_calls.append((url, json, headers))
        return self.token_responses.pop(0)

    def request(self, method, url, **kwargs):
        self.api_calls.append((method, url, kwargs["headers"]["Authorization"]))
        return self.api_responses.pop(0)


def issued(access, refresh="refresh-1"):
    return Response(201, {"access_token": access, "refresh_token": refresh})


@pytest.fixture
def server(monkeypatch):
    s = FakeServer()
    monkeypatch.setattr(fastauth.client.requests, "post", s.post)
    monkeypatch.setattr(fastauth.client.requests, "request", s.request)
    return s


def test_first_token_comes_from_the_access_key(server):
    access = token("a1")
    server.token_responses = [issued(access)]

    assert AuthClientV2(access_key="key-1").get_token() == access
    assert server.token_calls == [
        (TOKEN_ENDPOINT, {"grant_type": "access_key"}, {"Authorization": "Basic key-1"})
    ]


def test_valid_token_is_reused(server):
    server.token_responses = [issued(token("a1"))]
    client = AuthClientV2(access_key="key-1")

    assert client.get_token() == client.get_token()
    assert len(server.token_calls) == 1


def test_token_close_to_expiry_is_refreshed_with_the_refresh_token(server):
    fresh = token("a2")
    server.token_responses = [issued(token("a1", expires_in=10), refresh="refresh-1"), issued(fresh)]
    client = AuthClientV2(access_key="key-1")
    client.get_token()

    assert client.get_token() == fresh
    assert server.token_calls[1] == (
        TOKEN_ENDPOINT,
        {"grant_type": "refresh_token"},
        {"Authorization": "Bearer refresh-1"},
    )


def test_rejected_refresh_falls_back_to_the_access_key(server):
    fresh = token("a2")
    server.token_responses = [issued(token("a1", expires_in=10)), Response(401), issued(fresh)]
    client = AuthClientV2(access_key="key-1")
    client.get_token()

    assert client.get_token() == fresh
    assert server.token_calls[2][1] == {"grant_type": "access_key"}


def test_server_error_on_the_access_key_raises(server):
    server.token_responses = [Response(503)]

    with pytest.raises(AuthenticationServerException):
        AuthClientV2(access_key="key-1").get_token()


def test_request_sends_the_token_and_retries_once_after_401(server):
    first, second = token("a1"), token("a2")
    server.token_responses = [issued(first), issued(second)]
    server.api_responses = [Response(401), Response(200)]

    res = AuthClientV2(access_key="key-1").get("http://app.example.com/api/cars/3")

    assert res.status_code == 200
    assert server.api_calls == [
        ("GET", "http://app.example.com/api/cars/3", f"Bearer {first}"),
        ("GET", "http://app.example.com/api/cars/3", f"Bearer {second}"),
    ]
