import sys
from types import ModuleType

import pytest
from fastapi import Depends, FastAPI
from fastapi.testclient import TestClient

import fastauth.sign_in
from fastauth import SessionStore, SignedInUser, get_signed_in_user, sign_in_router


# What a sign-in does is tested in clients/auth-core and, through FastAPI, in clients/contract.
@pytest.fixture
def browser(monkeypatch):
    module = ModuleType("app_sessions_of_test")
    module.session_store = SessionStore(
        read=lambda key: None, add=lambda *_: None, replace=lambda *_: False, delete=lambda key: None
    )
    monkeypatch.setitem(sys.modules, "app_sessions_of_test", module)
    fastauth.sign_in._sign_in.cache_clear()
    app = FastAPI()
    app.include_router(sign_in_router())

    @app.get("/me")
    def me(user: SignedInUser = Depends(get_signed_in_user)):
        return user.id

    yield TestClient(app, base_url="https://app.example.com", follow_redirects=False)
    fastauth.sign_in._sign_in.cache_clear()


def test_answers_as_the_exceptions_of_fastapi(browser):
    for path in ("/me", "/auth/me"):
        res = browser.get(path)
        assert (res.status_code, res.json()) == (401, {"detail": "サインインしていません。"})


def test_leaves_the_sign_in_out_of_the_api_document(browser):
    assert list(browser.get("/openapi.json").json()["paths"]) == ["/me"]
