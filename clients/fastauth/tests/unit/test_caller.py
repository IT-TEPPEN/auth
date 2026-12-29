import pytest
from fastapi import Depends, FastAPI, Security
from fastapi.testclient import TestClient

import fastauth.caller
from fastauth import Caller, get_caller


# How a token is checked is tested in clients/auth-core and, through FastAPI, in clients/contract.
@pytest.fixture
def client():
    app = FastAPI()

    @app.get("/orders")
    def orders(caller: Caller = Security(get_caller, scopes=["orders:read"])):
        return "orders"

    @app.get("/forgotten")
    def forgotten(caller: Caller = Depends(get_caller)):
        return "open"

    return TestClient(app, raise_server_exceptions=False)


def test_answers_as_the_exceptions_of_fastapi(client):
    res = client.get("/orders")

    assert (res.status_code, res.json()) == (401, {"detail": "トークンがありません。"})
    assert res.headers["WWW-Authenticate"] == "Bearer"


def test_an_operation_without_scopes_is_closed(client):
    assert client.get("/forgotten").status_code == 500


def test_needs_the_settings(client, monkeypatch):
    monkeypatch.setattr(fastauth.caller, "AUTH_API_IDENTIFIER", None)

    assert client.get("/orders").status_code == 500


def test_says_in_the_api_document_that_it_takes_a_token(client):
    assert client.get("/openapi.json").json()["paths"]["/orders"]["get"]["security"] == [{"HTTPBearer": ["orders:read"]}]
