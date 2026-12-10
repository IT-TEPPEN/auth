"""ユーザーが他のアプリ（usecase）向けに発行するトークン /api/tokens の検証。"""

import jwt
import pytest
import requests

from support.api import new_employee_num, unique


@pytest.fixture
def jwks(base_url):
    return jwt.PyJWKClient(f"{base_url}/tokens/jwks")


@pytest.fixture
def member(api, admin):
    """組織（部 > 課）に所属し、氏名が分かっているユーザー。"""
    parent = api.create_organization(admin, name=unique("部"))
    child = api.create_organization(admin, name="物流ソリューション課", parent=parent["id"])
    employee_num = new_employee_num()
    user = api.new_user(admin, employee_num=employee_num, last_name="渡辺", first_name="三郎")
    api.assign_member(admin, child["id"], user.id)
    user = api.sign_in(user.email, user.password)
    return user, employee_num, parent, child


def _issue(session, base_url, usecase):
    return session.post(f"{base_url}/tokens", json={"usecase": usecase})


def _assert_user_claims(payload, member, settings, usecase):
    user, employee_num, parent, child = member
    assert payload["id"] == user.id
    assert payload["email"] == user.email
    assert payload["employee_num"] == employee_num
    assert payload["name"] == "渡辺 三郎"
    assert payload["last_name"] == "渡辺"
    assert payload["first_name"] == "三郎"
    assert payload["phs_number"] is None
    assert payload["validated"] is True
    assert payload["initialized"] is True
    assert payload["is_admin"] is False
    assert payload["organization_id"] == child["id"]
    assert payload["organization_name"] == child["name"]
    assert payload["organization_full_name"] == f"{parent['name']} {child['name']}"
    assert payload["iss"] == settings.jwt_iss
    assert payload["aud"] == usecase


def test_正常系_他アプリ用のトークンを発行できJWKSで検証できる(base_url, settings, jwks, member):
    user = member[0]

    response = _issue(user.session, base_url, "other_app")

    assert response.status_code == 200
    body = response.json()
    access = jwt.decode(
        body["access_token"],
        jwks.get_signing_key_from_jwt(body["access_token"]).key,
        algorithms=["RS256"],
        audience="other_app",
    )
    _assert_user_claims(access, member, settings, "other_app")
    refresh = jwt.decode(body["refresh_token"], options={"verify_signature": False})
    assert refresh["id"] == user.id


def test_正常系_他アプリ用のトークンをリフレッシュできる(base_url, settings, member):
    user = member[0]
    issued = _issue(user.session, base_url, "other_app").json()

    response = user.session.post(
        f"{base_url}/tokens/refresh",
        json={"usecase": "other_app"},
        headers={"Authorization": f"Bearer {issued['refresh_token']}"},
    )

    assert response.status_code == 200
    access = jwt.decode(response.json()["access_token"], options={"verify_signature": False})
    _assert_user_claims(access, member, settings, "other_app")
    assert jwt.decode(response.json()["refresh_token"], options={"verify_signature": False})["id"] == user.id


def test_異常系_認証アプリ自身のusecaseは指定できない(base_url, user1):
    response = _issue(user1.session, base_url, "authentication")

    assert response.status_code == 400
    assert response.json() == {"detail": "[UTK002] ユースケースが不正です。"}


def test_異常系_許可されていないアプリには発行できない(base_url, settings, user1):
    assert "not_registered_app" not in settings.allowed_application_hosts

    response = _issue(user1.session, base_url, "not_registered_app")

    assert response.status_code == 400
    assert response.json() == {"detail": "[UTK002] ユースケースが不正です。"}


def test_異常系_ユーザー情報が未登録だと発行できない(api, base_url):
    session, _ = api.sign_up()

    response = _issue(session, base_url, "other_app")

    assert response.status_code == 403
    assert response.json() == {
        "detail": "[UTK401] トークンの初期化が完了するまでの操作は許可されていません。"
    }


def test_異常系_未サインインでは発行できない(base_url, anonymous):
    response = _issue(anonymous, base_url, "other_app")

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def _refresh(base_url, refresh_token, usecase="other_app"):
    return requests.post(
        f"{base_url}/tokens/refresh",
        json={"usecase": usecase},
        headers={"Authorization": f"Bearer {refresh_token}"},
    )


def test_異常系_usecaseを指定しないと422(base_url, user1):
    response = user1.session.post(f"{base_url}/tokens", json={})

    assert response.status_code == 422
    assert response.json() == {
        "detail": [{"type": "missing", "loc": ["body", "usecase"], "msg": "Field required", "input": {}}]
    }


def test_異常系_発行時と違うusecaseではリフレッシュできない(base_url, user1):
    issued = _issue(user1.session, base_url, "other_app").json()

    response = _refresh(base_url, issued["refresh_token"], usecase="app2")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK104] 有効なリフレッシュトークンが見つかりませんでした。"}


@pytest.mark.parametrize("kind", ["access_token", "garbage"])
def test_異常系_リフレッシュトークンでないものではリフレッシュできない(base_url, user1, kind):
    issued = _issue(user1.session, base_url, "other_app").json()
    token = issued["access_token"] if kind == "access_token" else "abc.def.ghi"

    response = _refresh(base_url, token)

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK303] Refresh Tokenのエラーが発生しました。"}


def test_異常系_リフレッシュでusecaseを指定しないと422(base_url, user1):
    issued = _issue(user1.session, base_url, "other_app").json()

    response = requests.post(
        f"{base_url}/tokens/refresh",
        json={},
        headers={"Authorization": f"Bearer {issued['refresh_token']}"},
    )

    assert response.status_code == 422
    assert response.json()["detail"][0]["loc"] == ["body", "usecase"]


def test_仕様確認_リフレッシュ前のリフレッシュトークンも使える(base_url, user1):
    """現状の動き。リフレッシュのたびに新しいセッションを作り、前のセッションを残す。"""
    issued = _issue(user1.session, base_url, "other_app").json()
    assert _refresh(base_url, issued["refresh_token"]).status_code == 200

    response = _refresh(base_url, issued["refresh_token"])

    assert response.status_code == 200
