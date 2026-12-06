"""GET /api/auth/sign-in が返すトークンの中身（ペイロード）の検証。"""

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
