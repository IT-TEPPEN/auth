import pytest
from fastapi import Depends, FastAPI
from fastapi.testclient import TestClient

import fastauth.authorization
from fastauth import Person, SystemUser, authorize


# Whom it lets in is tested in clients/auth-core and, through FastAPI, in clients/contract.
def test_answers_as_the_exceptions_of_fastapi(app_sessions_module):
    app = FastAPI()

    @app.get("/orders")
    def orders(who: SystemUser = Depends(authorize(SystemUser, scopes=["orders:read"]))):
        return "orders"

    @app.get("/page")
    def page(who: Person = Depends(authorize(Person))):
        return "page"

    client = TestClient(app)
    res = client.get("/orders")

    assert (res.status_code, res.json()) == (401, {"detail": "トークンがありません。"})
    assert res.headers["WWW-Authenticate"] == "Bearer"
    paths = client.get("/openapi.json").json()["paths"]
    assert paths["/orders"]["get"]["security"] == [{"HTTPBearer": ["orders:read"]}]
    assert "security" not in paths["/page"]["get"]


@pytest.mark.parametrize(
    "missing, kinds, scopes",
    [("AUTH_API_IDENTIFIER", (Person,), ["orders:read"]), ("AUTH_CLIENT_SECRET", (Person,), [])],
)
def test_needs_the_settings_from_the_start(monkeypatch, missing, kinds, scopes):
    monkeypatch.setattr(fastauth.authorization, missing, None)

    with pytest.raises(Exception, match=missing):
        authorize(*kinds, scopes=scopes)
