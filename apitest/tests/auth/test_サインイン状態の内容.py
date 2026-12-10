"""GET /api/auth/sign-in が返すトークンの中身（ペイロード）の検証。"""

import pytest
import requests

from support.api import new_employee_num, unique


def test_正常系_ユーザー情報が未登録のユーザー(api, base_url, settings):
    session, body = api.sign_up()

    response = session.get(f"{base_url}/auth/sign-in")

    assert response.status_code == 200
    data = response.json()
    assert data["id"] == body["user_id"]
    assert data["email"] == body["email"]
    assert data["aud"] == "authentication"
    assert data["iss"] == settings.jwt_iss
    assert data["initialized"] is False
    assert data["validated"] is False
    for key in (
        "employee_num",
        "name",
        "last_name",
        "first_name",
        "phs_number",
        "is_admin",
        "organization_id",
        "organization_name",
        "organization_full_name",
    ):
        assert data[key] is None, key


def test_正常系_組織に所属していないユーザー(api, base_url, settings, admin):
    employee_num = new_employee_num()
    user = api.new_user(admin, employee_num=employee_num, last_name="佐藤", first_name="次郎")

    data = user.session.get(f"{base_url}/auth/sign-in").json()

    assert data["initialized"] is True
    assert data["validated"] is True
    assert data["is_admin"] is False
    assert data["employee_num"] == employee_num
    assert data["name"] == "佐藤 次郎"
    assert data["last_name"] == "佐藤"
    assert data["first_name"] == "次郎"
    assert data["phs_number"] is None
    assert data["organization_id"] is None
    # 未所属のときは None ではなく空文字になる（現状の実装）
    assert data["organization_name"] == ""
    assert data["organization_full_name"] == ""
    assert data["iss"] == settings.jwt_iss


def test_正常系_組織に所属しているユーザーは上位組織を含む組織名を持つ(api, base_url, admin, user1):
    parent = api.create_organization(admin, name=unique("部"))
    child = api.create_organization(admin, name=unique("課"), parent=parent["id"])
    api.assign_member(admin, child["id"], user1.id)
    user = api.sign_in(user1.email, user1.password)  # 所属を反映したトークンを取り直す

    data = user.session.get(f"{base_url}/auth/sign-in").json()

    assert data["organization_id"] == child["id"]
    assert data["organization_name"] == child["name"]
    assert data["organization_full_name"] == f"{parent['name']} {child['name']}"


def test_異常系_Bearerトークンなしではトークンによる確認ができない(base_url):
    response = requests.get(
        f"{base_url}/auth/sign-in-from-token", params={"usecase": "authentication"}
    )

    assert response.status_code == 403


# ---- Bearer トークンによる確認（GET /api/auth/sign-in-from-token。fastauth が使う） ----

MSG_BAD_ACCESS_TOKEN = "[UTK201] Access Tokenが不正です。"


def _from_token(token, usecase="app1", base_url=None):
    params = {"usecase": usecase} if usecase is not None else {}
    return requests.get(
        f"{base_url}/auth/sign-in-from-token",
        params=params,
        headers={"Authorization": f"Bearer {token}"},
    )


@pytest.fixture
def app1_tokens(base_url, user1):
    res = user1.session.post(f"{base_url}/tokens", json={"usecase": "app1"})
    assert res.status_code == 200, res.text
    return res.json()


def test_正常系_他アプリ用のアクセストークンでサインイン状態を確認できる(
    api, base_url, settings, admin
):
    parent = api.create_organization(admin, name=unique("部"))
    child = api.create_organization(admin, name=unique("課"), parent=parent["id"])
    employee_num = new_employee_num()
    user = api.new_user(
        admin, employee_num=employee_num, last_name="佐藤", first_name="次郎", phs_number="1234"
    )
    api.assign_member(admin, child["id"], user.id)
    user = api.sign_in(user.email, user.password)
    token = user.session.post(f"{base_url}/tokens", json={"usecase": "app1"}).json()["access_token"]

    response = _from_token(token, base_url=base_url)

    assert response.status_code == 200
    data = response.json()
    assert data == {
        **data,
        "id": user.id,
        "email": user.email,
        "employee_num": employee_num,
        "name": "佐藤 次郎",
        "last_name": "佐藤",
        "first_name": "次郎",
        "phs_number": "1234",
        "validated": True,
        "initialized": True,
        "is_admin": False,
        "organization_id": child["id"],
        "organization_name": child["name"],
        "organization_full_name": f"{parent['name']} {child['name']}",
        "iss": settings.jwt_iss,
        "aud": "app1",
    }
    for key in ("iat", "exp", "dt_iat", "dt_exp"):
        assert data[key], key
    assert data["exp"] > data["iat"]


def test_正常系_認証アプリ自身のアクセストークンはusecaseにauthenticationを指定して確認できる(
    base_url, user1
):
    token = user1.session.cookies.get("access_token")

    response = _from_token(token, usecase="authentication", base_url=base_url)

    assert response.status_code == 200
    assert response.json()["id"] == user1.id
    assert response.json()["aud"] == "authentication"


def test_異常系_トークンの宛先と違うusecaseでは確認できない(base_url, user1, app1_tokens):
    for token, usecase in [
        (app1_tokens["access_token"], "app2"),
        (user1.session.cookies.get("access_token"), "app1"),
    ]:
        response = _from_token(token, usecase=usecase, base_url=base_url)

        assert response.status_code == 401, usecase
        assert response.json() == {"detail": MSG_BAD_ACCESS_TOKEN}


@pytest.mark.parametrize("kind", ["refresh_token", "tampered", "garbage"])
def test_異常系_アクセストークンでないものでは確認できない(base_url, app1_tokens, kind):
    access = app1_tokens["access_token"]
    token = {
        "refresh_token": app1_tokens["refresh_token"],
        "tampered": access[:-4] + ("AAAA" if access[-4:] != "AAAA" else "BBBB"),
        "garbage": "abc.def.ghi",
    }[kind]

    response = _from_token(token, base_url=base_url)

    assert response.status_code == 401
    assert response.json() == {"detail": MSG_BAD_ACCESS_TOKEN}


def test_異常系_usecaseを指定しないと422(base_url, app1_tokens):
    response = _from_token(app1_tokens["access_token"], usecase=None, base_url=base_url)

    assert response.status_code == 422
    assert response.json() == {
        "detail": [{"type": "missing", "loc": ["query", "usecase"], "msg": "Field required", "input": None}]
    }
