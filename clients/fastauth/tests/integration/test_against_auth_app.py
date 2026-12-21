import pytest
from fastapi import Depends, FastAPI
from fastapi.testclient import TestClient
from support.api import new_employee_num, unique


@pytest.fixture
def app(fastauth):
    app = FastAPI()

    @app.get("/v2")
    def v2(payload: fastauth.PayloadV2 = Depends(fastauth.decode_v2)):
        return payload.model_dump()

    @app.get("/v1")
    def v1(payload=Depends(fastauth.get_bearer_access_token_decode)):
        return payload.model_dump()

    return TestClient(app)


def bearer(token):
    return {"Authorization": f"Bearer {token}"}


def test_user_token_is_checked_with_the_jwks(app, user, user_token):
    res = app.get("/v2", headers=bearer(user_token()))

    assert res.status_code == 200, res.text
    body = res.json()
    assert body["user_type"] == "user"
    assert body["id"] == user.id
    assert body["sub"] == str(user.id)
    assert body["email"] == user.email


def test_v1_accepts_a_user_token(app, user, user_token):
    res = app.get("/v1", headers=bearer(user_token()))

    assert res.status_code == 200, res.text
    assert res.json()["id"] == user.id


def test_user_token_for_another_app_is_rejected(app, user_token):
    assert app.get("/v2", headers=bearer(user_token("app1"))).status_code == 400


def test_get_user(fastauth, user):
    found = fastauth.get_user(user.id)

    assert found.id == user.id
    assert found.email == user.email
    assert found.phs_number == "1234"


def test_get_user_not_found_is_none(fastauth):
    assert fastauth.get_user(2_000_000_000) is None


def test_get_users_by_ids_and_email(fastauth, api, admin, user):
    other = api.new_user(admin, employee_num=new_employee_num(), phs_number="5678")

    assert sorted(u.id for u in fastauth.get_users(user_ids=[user.id, other.id])) == sorted(
        [user.id, other.id]
    )
    assert [u.id for u in fastauth.get_users(email=user.email)] == [user.id]


def test_get_organization_and_organizations(fastauth, api, admin, user):
    org = api.create_organization(admin, name=unique("org"))
    api.assign_member(admin, org["id"], user.id)

    detail = fastauth.get_organization(org["id"])
    assert detail.name == org["name"]
    assert [u.id for u in detail.users] == [user.id]
    assert org["id"] in {o.id for o in fastauth.get_organizations()}

