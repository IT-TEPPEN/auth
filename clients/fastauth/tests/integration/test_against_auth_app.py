import time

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



def test_the_app_is_approved_from_its_setup_page(fastauth, tmp_path, base_url, admin, app_id):
    app = FastAPI()
    app.include_router(fastauth.auth_setup_router(key_store=fastauth.file_key_store(tmp_path / "key.json")))
    client = TestClient(app, follow_redirects=False)

    started = client.post("/auth-setup")
    assert started.status_code == 303, started.text
    page, user_code = started.headers["location"].split("?user_code=")
    assert page == "https://auth.example.com/app-registrations"
    assert "承認待ち" in client.get("/auth-setup").text

    registration = f"{base_url}/v3/app-registrations/{user_code}"
    res = admin.session.post(f"{registration}/request", json={"repository_url": "https://git.example.com/app"})
    assert res.status_code == 200, res.text
    assert admin.session.post(f"{registration}/approve").status_code == 200

    time.sleep(6.5)  # the interval between two questions
    approved = client.get("/auth-setup").text
    assert "承認済み" in approved
    thumbprint = admin.session.get(f"{base_url}/v3/apps/{app_id}").json()["approval"]["key_thumbprint"]
    assert thumbprint in approved
