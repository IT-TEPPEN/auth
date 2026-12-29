import io

import pytest
import requests

import fastauth.api_auth
from conftest import response, tokens_sent
from fastauth import ApiAuth, start_trace, trace_headers
from fastauth.exceptions import AppNotApprovedException

STOCK = "https://auth.example.com/apis/api-stock"
URL = "https://stock.example.com/items"


@pytest.fixture
def auth():
    return ApiAuth(STOCK)


def test_calls_with_a_token_for_that_api_and_the_trace(approve, api, auth_app, auth):
    approve()
    api.answers += [response(200, ["a"]), response(200, [])]
    start_trace()

    assert requests.get(URL, auth=auth, timeout=10).json() == ["a"]
    requests.get(URL, auth=ApiAuth(STOCK), timeout=10)

    assert auth_app.resources == [STOCK]  # one token for both
    assert tokens_sent(api) == ["Bearer token-1"] * 2
    assert api.calls[0].headers["traceparent"] == trace_headers()["traceparent"]


def test_each_api_and_system_user_has_its_own_token(approve, api, auth_app, auth, monkeypatch):
    approve()
    api.answers += [response(200, []) for _ in range(3)]
    asked_for = []
    monkeypatch.setattr(
        auth_app, "_status_of_signer", lambda assertion, subject: asked_for.append(assertion) or "approved"
    )

    for each in (auth, ApiAuth("https://auth.example.com/apis/api-other"), ApiAuth(STOCK, system_user_id="sysuser-2")):
        requests.get(URL, auth=each, timeout=10)

    assert tokens_sent(api) == [f"Bearer token-{n}" for n in (1, 2, 3)]
    assert auth_app.resources[-3:] == [STOCK, "https://auth.example.com/apis/api-other", STOCK]


@pytest.mark.parametrize("body", [lambda: b"new", lambda: io.BytesIO(b"new")])
def test_sends_the_same_request_again_with_a_new_token(approve, api, auth, body):
    approve()
    refusal = response(401, {})
    api.answers += [refusal, response(201, {})]

    res = requests.post(URL, data=body(), auth=auth, timeout=10)

    assert (res.status_code, res.history) == (201, [refusal])
    assert tokens_sent(api) == ["Bearer token-1", "Bearer token-2"]
    assert [call.body for call in api.calls] == [b"new", b"new"]
    assert api.calls[1].options == api.calls[0].options


def test_gives_up_after_one_more_try(approve, api, auth):
    approve()
    api.answers += [response(401, {}), response(401, {})]

    assert requests.get(URL, auth=auth, timeout=10).status_code == 401
    assert len(api.calls) == 2


def test_does_not_send_again_what_can_be_read_only_once(approve, api, auth):
    approve()
    api.answers += [response(401, {})]

    assert requests.post(URL, data=(part for part in [b"new"]), auth=auth, timeout=10).status_code == 401


def test_other_refusals_are_given_to_the_app(approve, api, auth):
    approve()
    api.answers += [response(403, {})]

    assert requests.get(URL, auth=auth, timeout=10).status_code == 403


def test_a_redirect_to_another_host_gets_no_token(approve, api, auth):
    approve()
    redirect = response(302, {})
    redirect.headers["Location"] = "https://elsewhere.example.org/"
    api.answers += [redirect, response(401, {})]

    assert requests.get(URL, auth=auth, timeout=10).status_code == 401
    assert tokens_sent(api) == ["Bearer token-1", None]


def test_never_calls_without_a_token_instead(app_keys_module, api, auth_app, auth, monkeypatch):
    with pytest.raises(AppNotApprovedException):
        requests.get(URL, auth=auth, timeout=10)
    assert api.calls == []

    monkeypatch.setattr(fastauth.api_auth, "AUTH_SYSTEM_USER_ID", None)
    with pytest.raises(Exception, match="AUTH_SYSTEM_USER_ID"):
        requests.get(URL, auth=ApiAuth(STOCK), timeout=10)
    assert api.calls == []
